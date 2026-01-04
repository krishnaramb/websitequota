## How to create the Universal Binary

If you only have one binary right now, you can "Fat-link" them using the built-in macOS tool called lipo. Run these commands in your terminal:

# 1. Build the Intel version
GOOS=darwin GOARCH=amd64 go build -o websitequota.intel main.go

# 2. Build the Apple Silicon version
GOOS=darwin GOARCH=arm64 go build -o websitequota.arm64 main.go

# 3. Merge them into one "Universal" file
lipo -create -output websitequota.universal websitequota.intel websitequota.arm64

# 4. Move it to your package's bin folder
mv websitequota.universal websitequota-pkg/root/usr/local/bin/websitequota


## Verify the binary type:

file websitequota-pkg/root/usr/local/bin/websitequota

This combination of errors—the Extension failing to fetch and the CLI failing to decode—confirms that two different things are trying to use the same port, or the daemon is in a "zombie" state where it’s not responding correctly to JSON requests.

Here is the "Nuclear Reset" to get your clean code running and communicating perfectly.

## 1. The Clean Slate
Before testing the new code, we must ensure the background service is dead. If launchd is still trying to run the old version, it will keep stealing the port.

Bash

## Stop the background service
sudo launchctl unload -w /Library/LaunchDaemons/com.websitequota.daemon.plist 2>/dev/null

## Force kill any "ghost" processes
sudo pkill -9 websitequota

## Verify the port is actually free (should return nothing)
sudo lsof -i :8787

## To test whether it will automatically remove the blocking 
sudo sqlite3 /var/lib/websitequota.db "DELETE FROM usage WHERE domain='youtube.com' AND date=date('now');"

