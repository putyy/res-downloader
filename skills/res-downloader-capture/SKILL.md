---
name: res-downloader-capture
description: >
  Run the core res-downloader capture workflow: start the local proxy,
  choose resource types, open WeChat Channels / Mini Programs / Douyin /
  Kuaishou / Xiaohongshu / music / web pages, download or export results,
  handle m3u8 and livestreams, and use WeChat video decrypt. Use when the
  user wants to sniff or download media with the app already installed.
---

# Capture and download with res-downloader

Docs: [docs/getting-started.md](../../docs/getting-started.md),
[docs/examples.md](../../docs/examples.md),
[docs/more.md](../../docs/more.md), English [README-EN.md](../../README-EN.md).

## Core workflow

1. Launch the app (Windows first run: **as administrator**).
2. Top-left: click **启动代理** / **开启抓取** (Start Proxy / Start Capture).
3. Confirm system proxy points at the app (default **`127.0.0.1:8899`**).
4. Optionally restrict resource types (video / audio / image / …); default is all.
5. Outside the app, open the content you care about.
6. Return to the home list — new media rows should appear.
7. Select items → **Download** (or copy link / batch export).

Keep the proxy running while browsing the source app. Stopping the proxy
or quitting res-downloader stops new captures.

## Platform playbooks

Patterns from project docs/examples (same idea everywhere: traffic must
pass through the local proxy):

### WeChat Channels (视频号)

- Open the channel feed or a specific video while proxy is on.
- Too much noise: disable **全量拦截** (full intercept) in settings, forward
  the video to a friend, open that shared detail page.
- Author catalog: open the creator profile and scroll.
- After download, use **视频解密（视频号）** / Decrypt Video when the file
  is still encrypted. You can also download via a third-party manager, then
  decrypt the local file from the row actions ([docs/more.md](../../docs/more.md)).

### Mini Programs / Official Accounts

- Open the Mini Program while capturing.
- If nothing appears: clear WeChat cache and remove/reopen the Mini Program
  ([docs/troubleshooting.md](../../docs/troubleshooting.md)).

### Douyin / Kuaishou / Xiaohongshu

- Open the target video or page in the official app or a web/in-app browser
  that uses the system proxy.
- Filter the list by type if the feed is noisy.

### KuGou / QQ Music

- Play or open the track while the proxy is capturing; download from the list.

### Generic web pages

- Browse with a normal browser that respects the system proxy
  (example in docs: open a site and watch requests appear).

### m3u8

- Rows typed as m3u8 can be previewed/downloaded with external tools the
  project recommends:
  - Preview: https://m3u8play.com/
  - Download: https://m3u8-down.gowas.cn/

### Livestreams

- Capture yields stream URLs more often than finished files.
- Record with [OBS](https://obsproject.com/) (project FAQ recommendation).

## List hygiene and batch ops

From [docs/more.md](../../docs/more.md):

- **Clear list** before reproducing a single resource.
- **Type filters** when the list is large.
- **Batch download** after multi-select.
- **Batch export / import** using `.resd` / text payloads to move queues
  between machines.
- **Copy link** for external downloaders when the built-in downloader is slow.

## Slow or large downloads

Suggested external downloaders from the README:

- [Neat Download Manager](https://www.neatdownloadmanager.com/index.php/en/)
- [Motrix](https://motrix.app/download)

Then use in-app decrypt for WeChat Channel files if needed.

## Settings reminders

- Hover the in-app **?** marks — almost every setting is documented there.
- Click **Save** after changes ([docs/more.md](../../docs/more.md)).
- Optional upstream proxy: config fields `UpstreamProxy`, `OpenProxy`,
  `DownloadProxy` (see `core/config.go`). Do not point upstream at the
  app’s own `Host:Port`.

## Phone capture (advanced)

Only when the mobile app speaks **HTTP(S)** through a user-trusted CA
(Android 7+ often blocks user CAs for apps):

1. Same LAN as the PC running res-downloader.
2. Install the res-downloader cert on the phone.
3. Set the phone Wi-Fi proxy to the PC IP and port `8899`.
4. Use the mobile app as usual.

Details: [docs/troubleshooting.md](../../docs/troubleshooting.md).

## When the list stays empty

Switch to `res-downloader-troubleshoot` (certificate trust, firewall,
system proxy, full-intercept noise, unsupported apps).
