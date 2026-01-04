const DAEMON_URL = "http://127.0.0.1:8787/usage";
const PULSE_INTERVAL_MINS = 0.5; // 30 seconds

// Helper: Extract domain from URL
const getDomain = (url) => {
  try {
    const hostname = new URL(url).hostname;
    return hostname.replace('www.', '');
  } catch (e) {
    return null;
  }
};

// The core reporting function
async function pulse() {
  chrome.idle.queryState(60, async (state) => {
    if (state !== "active") return;

    const [tab] = await chrome.tabs.query({ active: true, currentWindow: true });
    if (!tab || !tab.url || tab.url.startsWith('chrome://')) return;

    const domain = getDomain(tab.url);
    const now = Date.now();
    const storage = await chrome.storage.local.get(["lastPulse", "activeDomain"]);

    let secondsToReport = 0;

    if (storage.activeDomain === domain && storage.lastPulse) {
      // Scenario A: Continuing a session
      secondsToReport = Math.floor((now - storage.lastPulse) / 1000);
    } else {
      // Scenario B: New site opened! Report 1 second immediately to register activity
      secondsToReport = 1;
    }

    // Only report if we have valid seconds and it's not a huge jump (sleep/wake)
    if (secondsToReport > 0 && secondsToReport < 120) {
      try {
        const response = await fetch(DAEMON_URL, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ domain, seconds: secondsToReport })
        });
        const result = await response.json();
        if (result.blocked) handleBlock(tab.id, domain);
      } catch (err) {
        console.error("Daemon offline");
      }
    }

    await chrome.storage.local.set({ lastPulse: now, activeDomain: domain });
  });
}
// Redirect and Notify user
function handleBlock(tabId, domain) {
  // Pass the domain 'd' as a parameter to the HTML page
  const blockedUrl = chrome.runtime.getURL(`blocked.html?d=${domain}`);
  
  chrome.tabs.update(tabId, { url: blockedUrl });
  
  chrome.notifications.create({
    type: "basic",
    iconUrl: "icon.png",
    title: "Quota Reached",
    message: `Your daily time limit for ${domain} has been reached.`,
    priority: 2
  });
}

/* --- Event Listeners --- */

// Setup the heartbeat alarm
chrome.runtime.onInstalled.addListener(() => {
  chrome.alarms.create("heartbeat", { periodInMinutes: PULSE_INTERVAL_MINS });
  console.log("Quota Tracker Extension Installed.");
});

// Listen for the alarm
chrome.alarms.onAlarm.addListener((alarm) => {
  if (alarm.name === "heartbeat") {
    pulse();
  }
});

// Also pulse immediately when tabs or windows change
chrome.tabs.onActivated.addListener(pulse);
chrome.windows.onFocusChanged.addListener(pulse);