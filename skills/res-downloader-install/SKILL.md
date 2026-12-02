---
name: res-downloader-install
description: >
  Install res-downloader on Windows, macOS, or Linux from GitHub Releases
  (or Lanzou), grant network access, and install/trust the MITM certificate.
  Use when the user asks to install, set up, first-run, or build the app, or
  when certificate installation is part of onboarding. Prefer docs/installation.md
  and docs/getting-started.md over guesses.
---

# Install res-downloader

## Download

- GitHub Releases: https://github.com/putyy/res-downloader/releases
- Lanzou mirror (password `9vs5`): https://wwjv.lanzoum.com/b04wgtfyb
- Online docs: https://res.putyy.com/
- Install notes: [docs/installation.md](../../docs/installation.md)
- First run: [docs/getting-started.md](../../docs/getting-started.md)

Pick the asset that matches the OS/arch:

| OS | Typical asset |
|----|----------------|
| Windows | `*.exe` such as `win_amd64` / `x64-installer` |
| macOS | `.dmg` |
| Linux | `.deb` or a plain executable for the arch |

**Windows 7:** use release **2.3.0** (newer Wails builds drop Win7).

Related apps mentioned in the README (separate repos/branches):

- Mini UI (system browser): https://github.com/putyy/resd-mini
- Legacy Electron / Win7 line: `old` branch of this repository

## Windows

1. Close aggressive “security suite” software before installing.
2. Run the installer; **allow certificate installation** and **network access**.
3. First launch: right-click → **Run as administrator**.

## macOS

1. Open the `.dmg` and drag the app into Applications
   ([docs/installation.md](../../docs/installation.md)).
2. Allow certificate install / network prompts on first run.
3. If Gatekeeper says the app is damaged:

```shell
sudo xattr -d com.apple.quarantine /Applications/res-downloader.app
```

4. If capture fails, try turning the macOS firewall off temporarily
   ([docs/getting-started.md](../../docs/getting-started.md)).

Trusted-cert install (V3+), from [docs/troubleshooting.md](../../docs/troubleshooting.md):

```shell
sudo security add-trusted-cert -d -r trustRoot -k /Library/Keychains/System.keychain \
  /Users/$(whoami)/Library/Preferences/res-downloader/cert.crt \
  && touch /Users/$(whoami)/Library/Preferences/res-downloader/install.lock \
  && echo "安装完成"
```

## Linux

Replace version/arch with the asset you downloaded.

```shell
# Debian/Ubuntu package
sudo apt install ./res-downloader_*_linux_*.deb

# Or binary
chmod +x ./res-downloader_*_linux_*
sudo ./res-downloader_*_linux_*
```

## Certificate checklist (all platforms)

HTTPS sniffing **requires** the app CA to be trusted as a root certificate.

- Agree to cert install during setup.
- Manual cert download: in-app **?** help entry (also `/api/cert`).
- After trusting the cert, ensure the install lock file exists if the app
  keeps prompting (see `res-downloader-troubleshoot`).
- On first successful start the console prints `lockfile:` with the path
  (`main.go` / app startup).

## Build from source (contributors)

Only when the user wants to develop the app:

1. Go **1.22+** (module declares `go 1.22.0`, toolchain `go1.23.2`).
2. Node.js for `frontend/` (`wails.json` → `frontend:install` / `frontend:build`).
3. [Wails v2](https://wails.io/) CLI matching the module.
4. Read [CONTRIBUTING.md](../../CONTRIBUTING.md) before opening a PR
   (one concern per PR, conventional commits).

Exact `wails build` flags differ by OS; follow current Wails docs rather
than inventing flags.

## After install

Point the user to `res-downloader-capture` for the Start Proxy workflow, and
`res-downloader-troubleshoot` if the list stays empty or cert prompts repeat.
