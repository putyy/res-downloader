---
name: res-downloader-troubleshoot
description: >
  Diagnose res-downloader capture failures: missing/untrusted certificate,
  wrong system proxy (127.0.0.1:8899), firewall, empty resource lists,
  WeChat Channel noise, Mini Program cache, app won't open, macOS quarantine,
  or no internet after quitting. Use when sniffing fails or the user reports
  cert/proxy errors. Prefer docs/troubleshooting.md.
---

# Troubleshoot res-downloader

Primary doc: [docs/troubleshooting.md](../../docs/troubleshooting.md).
Also: [docs/getting-started.md](../../docs/getting-started.md), GitHub Issues
https://github.com/putyy/res-downloader/issues

Work top-down: **proxy running → system proxy → certificate → source app**.

## Nothing is intercepted

1. Confirm **启动代理 / 开启抓取** is on inside the app.
2. System proxy must be:
   - Address: `127.0.0.1`
   - Port: `8899` (unless the user changed `Port` in settings)
3. Certificate installed and trusted as a **root** CA.
   - “Link is not private” / repeated cert warnings usually mean the CA is missing.
   - Download cert from the in-app **?** help or `/api/cert`.
4. Disable firewall temporarily (especially macOS).
5. Remember: the tool is not universal — some apps never send capturable
   traffic through a user proxy.

## Certificate keeps asking to install

Create the install lock file the app expects. Startup logs print
`lockfile:` with the full path (`main.go`). Example on macOS:

```shell
touch /Users/$(whoami)/Library/Preferences/res-downloader/install.lock
```

macOS trust command (V3+):

```shell
sudo security add-trusted-cert -d -r trustRoot -k /Library/Keychains/System.keychain \
  /Users/$(whoami)/Library/Preferences/res-downloader/cert.crt \
  && touch /Users/$(whoami)/Library/Preferences/res-downloader/install.lock
```

## No internet after quitting the app

The system proxy may still point at `127.0.0.1:8899`. **Manually disable**
system proxy in OS network settings. Then restart the browser/apps.

## App won't open (used to work)

Delete the per-user config directory and relaunch:

| OS | Path |
|----|------|
| macOS | `~/Library/Preferences/res-downloader` |
| Windows | `%AppData%\res-downloader` (e.g. `C:\Users\<user>\AppData\Roaming\res-downloader`) |
| Linux | `~/.config/res-downloader` |

macOS example:

```shell
rm -rf /Users/$(whoami)/Library/Preferences/res-downloader
```

## macOS “damaged, can’t open”

```shell
sudo xattr -d com.apple.quarantine /Applications/res-downloader.app
```

## WeChat Channels: too many rows / can't find the video

- Turn **off** full intercept (全量拦截).
- Forward the video to a friend and open the shared detail page.
- For a creator’s videos, open their profile and browse.

## Mini Program resources missing

Clear WeChat storage/cache and delete the Mini Program, then reopen it
while capture is on.

## Mobile-only apps

Needs HTTP(S) through a user CA + phone Wi-Fi proxy to the PC. Android 7+
apps often ignore user CAs — there is no universal fix inside this project;
say so instead of inventing rooting steps.

## m3u8 / livestream follow-ups

- m3u8 preview/download helpers: https://m3u8play.com/ , https://m3u8-down.gowas.cn/
- Livestream recording: [OBS](https://obsproject.com/)

## Slow downloads / large file failures

Use an external manager (Neat Download Manager, Motrix), then WeChat
**视频解密** on the local file if required.

## Reset expectations

If a site never appears after cert + proxy are verified, treat it as
unsupported rather than fighting the sniffer. Point the user at Issues or
the Aixiang forum thread linked from the README.

## Report back

State which checks passed/failed (proxy toggle, `127.0.0.1:8899`, cert
trust, firewall, source app), and the exact doc section you followed.
