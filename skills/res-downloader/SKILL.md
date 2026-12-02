---
name: res-downloader
description: >
  Orient on res-downloader (爱享素材下载器): what it is, how proxy sniffing
  works, supported platforms and media types, and which companion skill to
  load next. Use when the user mentions res-downloader, 爱享素材下载器,
  capturing WeChat Channels / Douyin / Kuaishou / Xiaohongshu / music /
  m3u8 / livestream resources, or asks how this project's download workflow
  works. Prefer repository docs over guesses.
---

# res-downloader

res-downloader is a **desktop** resource sniffer and downloader built with
Go + [Wails](https://github.com/wailsapp/wails). It starts a local HTTP(S)
MITM proxy, watches traffic from the system (or a phone pointed at that
proxy), filters media responses, and lists them in the UI for download.

It is **not** a headless CLI or first-party MCP server. Day-to-day use is
through the GUI; this repository also exposes a small loopback HTTP API
used by the frontend (`/api/...` on the proxy host/port).

Canonical docs:

- Chinese README: [README.md](../../README.md)
- English README: [README-EN.md](../../README-EN.md)
- Online docs: https://res.putyy.com/
- Getting started: [docs/getting-started.md](../../docs/getting-started.md)
- Examples: [docs/examples.md](../../docs/examples.md)
- Troubleshooting: [docs/troubleshooting.md](../../docs/troubleshooting.md)
- Releases: https://github.com/putyy/res-downloader/releases

Educational / research use only — see the disclaimer in the README.

## How it works

1. Install the app and **trust its CA certificate** (required for HTTPS MITM).
2. Click **启动代理** / **开启抓取** (Start Proxy / Start Capture).
3. Default listen address: `127.0.0.1:8899` (`Host` / `Port` in config).
4. Open the target content outside the app (WeChat, browser, Mini Program, etc.).
5. Captured resources appear on the home list; download, filter, export, or decrypt from there.

Same idea as Fiddler / Charles / DevTools, with friendlier media filtering.

## Supported sources and types

Platforms commonly covered in project docs:

| Area | Examples |
|------|----------|
| Social / short video | WeChat Channels (视频号), Mini Programs, Douyin, Kuaishou, Xiaohongshu |
| Music | KuGou, QQ Music |
| Generic web | Pages opened in a browser (or in-app browser) |
| Stream formats | m3u8 playlists, livestream URLs |
| Media kinds | Video, audio, images, m3u8, live |

Not every site can be intercepted. Capture only works for traffic that
flows through the local proxy over protocols the MITM stack can see.

## Useful defaults (from `core/config.go`)

| Setting | Default |
|---------|---------|
| Host | `127.0.0.1` |
| Port | `8899` |
| Theme / locale | `lightTheme` / `zh` |
| Upstream proxy | off (`OpenProxy` false) |
| WeChat-oriented action | `WxAction` true |

Config is stored under the OS user config/preferences directory for
`res-downloader` (see the troubleshoot skill for paths).

## Loopback API surface (for developers)

The Wails middleware routes `/api/*` (see `core/middleware.go`), including:

- Proxy: `/api/proxy-open`, `/api/proxy-unset`, `/api/is-proxy`
- Config: `/api/get-config`, `/api/set-config`, `/api/app-info`
- List: `/api/clear`, `/api/delete`, `/api/set-type`
- Download: `/api/download`, `/api/cancel`, `/api/batch-export`
- Cert / WeChat: `/api/cert`, `/api/wx-file-decode`

Prefer the GUI unless the user is changing the app itself.

## Related skills

- `res-downloader-install` — releases, OS install, certificate trust
- `res-downloader-capture` — proxy workflow, platforms, download tips
- `res-downloader-troubleshoot` — cert, proxy, empty list, offline after quit

## Report back

When helping a user, say clearly:

- whether the proxy is expected to be on `127.0.0.1:8899`
- that HTTPS capture needs a trusted cert
- which companion skill / doc section you followed
- anything you could not verify on their machine
