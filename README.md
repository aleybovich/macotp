# macOTP

Native macOS TOTP app with Touch ID. Press a hotkey, authenticate, get your OTP.

## Install

```bash
make build
./macotp --install
```

Or just:

```bash
make install
```

Installs to `~/.local/bin/macotp` and sets up to start on login. The app runs in the background and listens for hotkeys.

**For auto-type to work:** Grant accessibility permission when prompted, or manually add `~/.local/bin/macotp` in:
System Settings > Privacy & Security > Accessibility

## Usage

Two modes:

**Cmd+Ctrl+P** - Show window with timer, click to copy OTP  
**Cmd+Ctrl+O** - Auto-type OTP directly into active field (no window, keeps browser focus)

First time you'll need to enter your TOTP seed (the base32 string from your authenticator).

Typical workflow for auto-type:
1. Click in OTP field on website
2. Press Cmd+Ctrl+O
3. Touch ID prompt
4. OTP types itself
5. Done

## How it works

- Seed stored in macOS Keychain
- Touch ID required every time you access OTP
- Seed loaded from keychain only when needed, cleared from memory after use
- Timer shows seconds until next code

## Uninstall

```bash
macotp --uninstall
```

Or:

```bash
make uninstall
```

## Development

```bash
make build    # build binary
make run      # run once
make test     # run tests
```

See [daemon/DAEMON.md](doc/DAEMON.md) for more details on daemon mode.