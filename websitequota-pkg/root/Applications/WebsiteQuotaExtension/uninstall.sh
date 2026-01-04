#!/bin/bash
# uninstall.sh: Remove the service and binary

if [ "$(id -u)" -ne 0 ]; then
    echo "Please run as root: sudo ./uninstall.sh"
    exit 1
fi

echo "Removing WebsiteQuota..."

# 1. Stop and Unload the Daemon
launchctl unload -w /Library/LaunchDaemons/com.websitequota.daemon.plist 2>/dev/null

# 2. Delete Files
rm -f /usr/local/bin/websitequota
rm -f /Library/LaunchDaemons/com.websitequota.daemon.plist
rm -f /var/log/websitequota.log
rm -f /var/log/websitequota.err

# 3. Optional: Clear receipts so Mac knows it's gone
pkgutil --forget com.websitequota.daemon 2>/dev/null

echo "Uninstall complete. Configuration files in /usr/local/etc were preserved."