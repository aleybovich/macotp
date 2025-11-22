# macOTP - Daemon Mode Setup

## Quick Start - Daemon Mode

To run macOTP in daemon mode (background process that starts on login):

1. **Build and sign the app:**
   ```bash
   make build
   codesign -s - macotp
   ```

2. **Install the Launch Agent:**
   ```bash
   cp com.macotp.daemon.plist ~/Library/LaunchAgents/
   launchctl load ~/Library/LaunchAgents/com.macotp.daemon.plist
   ```

3. **Usage:**
   - Press **Cmd+Ctrl+P** to show/hide the app window
   - The app runs in the background even when the window is closed
   - Click "Copy OTP" to copy and hide the window (it stays running)

## Managing the Daemon

**Check if running:**
```bash
launchctl list | grep macotp
```

**View logs:**
```bash
tail -f /tmp/macotp.log
tail -f /tmp/macotp.err
```

**Stop daemon:**
```bash
launchctl unload ~/Library/LaunchAgents/com.macotp.daemon.plist
```

**Start daemon:**
```bash
launchctl load ~/Library/LaunchAgents/com.macotp.daemon.plist
```

**Restart after code changes:**
```bash
make build
codesign -s - macotp
launchctl unload ~/Library/LaunchAgents/com.macotp.daemon.plist
launchctl load ~/Library/LaunchAgents/com.macotp.daemon.plist
```

## Remove from Startup

```bash
launchctl unload ~/Library/LaunchAgents/com.macotp.daemon.plist
rm ~/Library/LaunchAgents/com.macotp.daemon.plist
```

## Normal Mode (Non-Daemon)

To run the app normally (shows window, quits when closed):
```bash
./macotp
```

Or:
```bash
make run
```

## Troubleshooting

**App not responding to hotkey:**
- Check if the daemon is running: `launchctl list | grep macotp`
- Check logs: `tail -f /tmp/macotp.log`
- Restart the daemon (see above)

**Keychain permission popup every time:**
- Make sure the app is code-signed: `codesign -s - macotp`
- The Makefile's `run` target already does this

**Window not appearing:**
- The daemon starts hidden - press Cmd+Ctrl+P to show it
- Check logs to see if authentication failed
