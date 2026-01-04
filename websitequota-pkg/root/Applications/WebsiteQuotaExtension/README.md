# WebsiteQuota — macOS Website Time Limiter

WebsiteQuota is a macOS tool that limits how much time can be spent on specific websites per day.

It consists of:
- A background macOS service (daemon)
- A small Chrome extension

Together, they track website usage and automatically block sites when the daily limit is reached.

---

## How It Works (Simple Explanation)

1. The Chrome extension tracks which website tab is currently active
2. It sends usage time to a background service
3. When the daily limit is exceeded, the website is blocked on the system
4. Limits reset automatically every day

---

## What Was Installed

After installing the package, the following components are present:

- Daemon executable:  
  `/usr/local/bin/websitequota`

- Configuration file (editable):  
  `/usr/local/etc/websitequota.json`

- Background service (auto-starts on boot):  
  `com.websitequota.daemon`

- Chrome extension files:  
  `/Applications/WebsiteQuotaExtension/`

---

## Final Setup Step (Required)

⚠️ **The Chrome extension must be enabled manually**  
This is required by Chrome for security reasons.

### Enable the Chrome Extension

1. Open **Google Chrome**
2. Go to:  
   `chrome://extensions`
3. Turn on **Developer mode** (top-right)
4. Click **Load unpacked**
5. Select this folder:
/Applications/WebsiteQuotaExtension

6. The extension should now appear and stay enabled

---

## Checking Status

Open Terminal and run:

```bash
sudo websitequota status

```
This shows:

Daily usage per website

Configured limits

## Editing Website Limits

Edit the configuration file:
```bash
sudo vi /usr/local/etc/websitequota.json

```

Example:
```json
{
  "facebook.com": 120,
  "youtube.com": 300
}
```

Reload the configuration:
```bash
sudo websitequota reload

```
### Unblocking a Website
```sudo websitequota unblock facebook.com```

### Notes & Limitations

* Only the active Chrome tab is counted

* Background tabs are not counted

* Blocking applies on page reload or new navigation

* Existing open pages may remain visible until refreshed

## Uninstalling
To remove WebsiteQuota:
```bash
sudo launchctl unload /Library/LaunchDaemons/com.websitequota.daemon.plist
sudo rm -f /Library/LaunchDaemons/com.websitequota.daemon.plist
sudo rm -f /usr/local/bin/websitequota
sudo rm -f /usr/local/etc/websitequota.json
sudo rm -f /var/lib/websitequota.db
sudo rm -rf /Applications/WebsiteQuotaExtension
```
## Support
This is a personal tool intended for local use.
No data is sent outside your machine.




