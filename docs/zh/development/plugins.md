---
description: res-downloader 插件开发指南，涵盖 Manifest、权限、JavaScript API、页面脚本、资源模型、下载计划、WASM 和打包发布。
---

# 插件开发

本文面向插件开发者，说明插件目录、Manifest、权限、运行时 API、资源模型、下载计划、WASM 处理器、调试测试和发布流程。普通用户安装或管理插件请阅读[插件管理](../guide/plugin-management.md)。

res-downloader 的插件协议通过版本号区分。应用将捕获到的请求和响应信息传给插件，插件按约定的数据格式返回识别出的资源。插件不能直接访问 Go 对象、文件系统、Shell，也不能自行发起任意网络请求。

项目仓库中的 `plugins/` 用于开发独立插件，示例位于 `examples/plugins/`。随应用发布的官方插件配置见[维护应用内嵌插件](#维护应用内嵌插件)。

开发插件前建议依次阅读“选择插件类型 → 快速开始 → Manifest → 权限 → 资源模型 → JavaScript 钩子或声明式插件 → 校验和离线回放”。页面脚本、下载计划和 WASM 属于按需使用的高级能力。

当前支持：

- `declarative`：用 JSON/YAML 和受限 JSON Path 从单个 JSON 响应提取单轨资源。
- `javascript`：处理复杂 JSON、跨请求关联、自定义下载计划和资源刷新。
- 插件自带 WASM：在下载输入或输出阶段执行私有解密/转换算法。
- 资源操作：处理本地文件，或把插件自定义参数发送给匹配的页面脚本。
- 宿主下载能力：普通 HTTP、HLS，以及配置 FFmpeg 后的音视频合并、转封装、音频提取和直播录制。

## 选择插件类型

| 场景 | 建议 |
| --- | --- |
| 一个 JSON 响应直接包含标题和下载地址 | `declarative` |
| 需要条件判断、遍历复杂对象或多个清晰度 | `javascript` |
| 视频、音频来自不同请求，需要按作品 ID 合并 | `javascript` + 关联接口 |
| 链接会过期，需要下载前重新解析 | `javascript` + `refreshResource` |
| 下载后需要私有解密或字节转换 | JavaScript + 插件 WASM |
| 需要从页面运行环境取得播放器数据 | JavaScript + 页面脚本；仅在普通观察接口无法完成时使用 |

优先选择最简单的实现。能通过响应 JSON 提取时，不要申请页面脚本、响应修改或 FFmpeg 高级权限。

## 快速开始

### 1. 复制示例

从仓库根目录执行：

```bash
cp -R examples/plugins/javascript-basic ./plugins/com.example.my-plugin
```

简单 JSON API 可以复制 `declarative-basic`；WASM 示例位于 `wasm-xor`。也可以通过项目 CLI 交互创建 JavaScript 脚手架：

```bash
go run main.go plugin create
```

全部回车使用默认值，生成 `./plugins/com.example.my-plugin`，ID 和显示名称均为 `com.example.my-plugin`。也可以直接指定参数：

```bash
go run main.go plugin create ./plugins/com.example.my-plugin com.example.my-plugin "Example Video"
```

脚手架包含 `plugin.json`、`main.js`、`README.md`、`.gitignore`、空的 `fixtures/` 目录，以及调用共享发布流程的 `.github/workflows/release.yml`。

### 2. 修改 Manifest 和入口

修改插件 `id`、名称、版本、域名和匹配规则。ID 建议使用稳定的反向域名格式，如 `com.example.video`；社区插件不能使用 `builtin.` 或 `official.` 前缀（忽略大小写），详见[插件来源与保留 ID](extension-store.md#插件来源与保留-id)。

JavaScript 插件可在 `main.js` 中实现 `onObservation`，先完成“匹配一个响应并输出一个资源”的最小流程，再逐步加入关联、刷新或下载处理。

### 3. 准备脱敏 fixture

将一次代表性的请求/响应保存为 fixture，并删除 Cookie、Authorization、账号、签名和真实内容。fixture 应保留插件判断所必需的最小字段。

### 4. 静态校验和离线回放

```bash
go run main.go plugin lint ./plugins/com.example.my-plugin
go run main.go plugin replay ./plugins/com.example.my-plugin ./plugins/com.example.my-plugin/fixtures/video.json
```

`lint` 校验目录、Manifest、入口文件和权限关系；`replay` 在不启动代理的情况下执行 fixture。

### 5. 打包并安装

```bash
go run main.go plugin pack ./plugins/com.example.my-plugin
```

默认生成 `<插件目录>/dist/plugin.zip`，可在命令末尾指定其他输出路径。在应用“插件管理”中选择 ZIP 安装；开发期间也可将插件目录放入应用数据目录的 `plugins/`，再点击“重新加载”。本地 ZIP 的安装规则见[其他分发方式](extension-store.md#其他分发方式)。

## 开发时必须注意

- **最小权限**：只声明实际需要的域名和 capability，避免使用 `*` 域名。
- **最小 Body**：缩小 `match` 范围，不读取 Body 时明确设置 `readBody: false`，并为 `bodyLimit` 选择够用的最小值。
- **敏感数据**：不要记录或上报 Cookie、Authorization、账号、管理员密码和长期凭据；不需要持久化的 Header 使用 `nonPersistentHeaders`。
- **可靠关联**：多请求资源必须使用作品 ID、轨道 ID 或明确别名关联，不能按请求到达顺序猜测。
- **失败可理解**：地址过期时返回明确的刷新状态；数据不完整时保持资源为不可下载状态，不要生成看似成功的错误文件。
- **页面消息不可信**：页面脚本与网站代码处于同一环境，所有桥接消息都要校验类型、长度和业务字段。
- **合法使用**：插件不得用于绕过访问控制或未获授权的 DRM；fixture 和日志不得包含他人的私密数据。

## 插件目录与加载

每个插件使用一个独立目录：

```text
plugins/
└── com.example.video/
    ├── plugin.json
    ├── logo.png
    ├── main.js
    ├── decrypt.wasm
    ├── fixtures/
    │   └── video.json
    └── tests/
        └── main.test.js
```

Manifest 可使用 `plugin.json`、`plugin.yaml` 或 `plugin.yml`。ZIP 中的 Manifest 必须位于压缩包根目录或唯一顶层文件夹内。入口和资源文件必须使用插件目录内的相对路径；符号链接、越界路径和超限文件会被拒绝。

可在 Manifest 同级目录放置 `logo.png`，无需修改 Manifest。图标须为静态 PNG，文件不超过 32 KiB，宽高各不超过 256 像素，建议使用正方形图片。

插件在应用启动时加载一次，开发期间可点击“重新加载”；启停插件和保存插件设置也会刷新当前插件集合。目录名建议与 Manifest 的 `id` 相同。

官方插件随应用升级覆盖。需要二次开发时应复制为新的插件 ID。

JavaScript 测试放在插件仓库根目录的 `tests/`，建议命名为 `*.test.js`；离线回放数据放在 `fixtures/`。

打包固定排除以下内容，不读取 `.gitignore`：

- 目录：`.git/`、`.github/`、`.idea/`、`.vscode/`、`dist/`、`tests/`；
- 文件：输出的 ZIP 本身，以及 `.gitignore`、`.DS_Store`、`README.md`、`LICENSE`。

## Manifest

使用 JSON 时，可通过 [Manifest Schema 和编辑器类型声明](plugin-sdk.md)获得字段提示：

```yaml
id: com.example.video
name: Example Video
author:
  name: Example Developer
  url: https://example.com
version: 1.0.0
apiVersion: 1
runtime: javascript
entry: main.js
priority: 100

locales:
  zh:
    name: 示例视频插件
    description: 从示例站点发现视频资源。
  en:
    name: Example Video
    description: Discovers videos from the example site.

permissions:
  domains: [api.example.com, "*.cdn.example.com"]
  capabilities:
    - observe-response
    - read-response-body
    - emit-resource
  bodyLimit: 4194304

match:
  - stage: response
    host: api.example.com
    path: /api/videos/*
    readBody: true
    contentTypes: [application/json, "application/json;*"]

resourceKinds:
  - id: media.video
    icon: video
    color: "#2080f0"
    locales:
      zh: {name: 视频}
      en: {name: Video}

settingsSchema:
  type: object
  properties:
    enableLog:
      type: boolean
      default: false
      x-locales:
        zh: {name: 启用日志, description: 记录插件调试日志，排查问题时开启。}
        en: {name: Enable logging, description: Record plugin debug logs for troubleshooting.}
    minimumSize:
      type: number
      default: 0
      x-locales:
        zh: {name: 最小大小, description: 小于该字节数的资源不会被插件输出。}
        en: {name: Minimum size, description: Resources smaller than this byte count are ignored.}
```

主要字段：

| 字段 | 必填 | 说明                                                                                       |
| --- | --- |------------------------------------------------------------------------------------------|
| `id` | 是 | 最长 64 个字符，只能包含字母、数字、点、短横线和下划线；保留前缀忽略大小写，使用条件见[插件来源与保留 ID](extension-store.md#插件来源与保留-id) |
| `name` | 是 | 无本地化文案时显示的插件名称                                                                           |
| `author` | 否 | `name` 显示在插件卡片；`url` 只能是 HTTP/HTTPS 地址                                                   |
| `version` | 是 | 语义化版本，例如 `1.0.0`                                                                         |
| `apiVersion` | 是 | 当前必须为 `1`                                                                                |
| `runtime` | 是 | `javascript` 或 `declarative`                                                             |
| `entry` | JavaScript 必填 | 插件目录内的 `.js` 入口，最大 1 MiB                                                                 |
| `priority` | 否 | 数值越大越先执行；同一个请求可以由多个插件处理                                                                  |
| `permissions` | 是 | 允许访问的域名、能力和 Body 上限                                                                      |
| `match` | 是 | 请求或响应匹配规则；空数组表示匹配权限域名内的所有允许阶段                                                            |
| `locales` | 否 | 插件名称和描述的多语言文案                                                                            |
| `resourceKinds` | 否 | 插件提供的站点细分类和展示文案                                                                          |
| `settingsSchema` | 否 | 插件设置的结构、默认值和表单提示                                                                         |
| `pageScripts` | 否 | 由宿主注入匹配 HTML 页面的脚本                                                                       |
| `extractors` | 声明式必填 | 从 JSON Body 提取资源的规则                                                                      |
| `processors` | 否 | 插件自带的 WASM 处理器                                                                           |
| `operations` | 否 | 独立业务能力及输入输出契约，见[业务操作](operations.md)                                                     |
| `actions` | 否 | 由宿主渲染的本地文件处理或业务操作引用                                                                      |
| `requires` | 否 | 可选宿主工具要求，例如 `ffmpeg: ">=6.0"`                                                            |

`match` 中的 `host`、`path` 和完整 `url` 支持 `*` 通配符；`method` 忽略大小写。`contentTypes` 匹配响应 Content-Type，`readBody` 决定命中该规则时是否需要 Body。只依赖 URL 或响应头时应明确设置 `readBody: false`。

`resourceKinds` 会出现在首页抓取类型中，用户既可以按稳定的 `primaryType` 宽泛筛选，也可以按插件的 `kind` 精确筛选。

`settingsSchema` 支持 `string`、`number`、`integer`、`boolean`、`object`、`array` 和 `enum` 的基础校验。基础类型会在插件管理页生成表单；复杂结构仍可使用高级 JSON 编辑。

当前支持中文（`zh`）和英文（`en`）。插件的 `locales`、设置的 `x-locales` 和枚举的 `x-enumLabels` 统一使用这两个语言键，并提供对应文案。

设置属性可以使用 `x-locales` 提供本地化名称和说明；枚举可以使用 `x-enumLabels` 提供选项文案：

```yaml
quality:
  type: string
  enum: [default, high, low]
  default: default
  x-locales:
    zh: {name: 下载画质, description: 选择插件请求资源时使用的画质。}
    en: {name: Download quality, description: Select the quality requested by the plugin.}
  x-enumLabels:
    zh: {default: 默认, high: 高清, low: 低清}
    en: {default: Default, high: High, low: Low}
```

## 权限

| capability | 作用 | 前置条件或注意事项 |
| --- | --- | --- |
| `observe-request` | 接收请求 URL、Header 等元数据 | 仅限 `permissions.domains` 和 `match` 命中范围 |
| `read-request-body` | 读取匹配请求的 Body | 需要 `observe-request`，仅在确有必要时申请 |
| `intercept-request` | 返回本地合成响应 | 需要 `observe-request`，会改变页面行为 |
| `observe-response` | 接收响应状态、Header 等元数据 | 常规资源发现的基础权限 |
| `read-response-body` | 读取匹配响应的 Body | 需要 `observe-response`，受 `bodyLimit` 限制 |
| `modify-response` | 修改匹配响应 | 需要 `observe-response`，截断 Body 不可修改 |
| `emit-resource` | 上报资源 | 输出仍会经过宿主校验 |
| `process-download` | 调用本插件声明的 WASM 处理器 | 不能选择任意本地文件或模块 |
| `media.basic` | 使用 mux、remux、音频提取等受控媒体操作 | 需要用户配置兼容的 FFmpeg |
| `media.ffmpeg` | 使用 FFmpeg 参数数组高级接口 | 不经过 Shell；需要 FFmpeg |
| `media.ffmpeg.network` | 允许 FFmpeg 读取插件提供的 HLS/直播地址 | 下载地址必须是合法的 HTTP/HTTPS URL；这是敏感权限 |
| `inject-page-script` | 在匹配 HTML 页面中注入脚本 | 目标域名必须被 TLS 拦截且允许安全注入 |
| `page-bridge` | 页面脚本与插件运行时交换 JSON 消息，或执行声明的业务操作 | 需要 `inject-page-script` |
| `capture-response-body` | 缓存 Range 响应、页面分片，或通过 `api.capture.save` 保存插件生成的文件 | 需要 `observe-response`；页面分片还需要 `inject-page-script` 和 `page-bridge` |
| `enqueue-download` | 页面消息上报资源后自动创建下载任务 | 需要 `page-bridge` 和 `emit-resource`；属于会写入下载目录的敏感权限 |

Body 只有在域名、规则和读取权限同时满足时才会进入插件。超过 `bodyLimit` 后快照会标记 `truncated`，截断响应不能被插件修改。

每次 JavaScript 钩子调用都在独立的运行环境中执行。主要限制如下：

| 项目 | 限制 |
| --- | --- |
| 脚本大小 | 最大 1 MiB |
| 单次执行时间 | 最多 5 秒，包含运行环境初始化、钩子执行和返回结果的转换 |
| 含排队的总时间 | 最多 10 秒，包含等待其他调用结束的时间 |
| 并发调用数 | 每个插件最多同时执行 4 次 |

请求取消会中断对应执行；已超时但尚未退出的调用仍占用并发名额。连续失败会暂停插件执行，修复后需重新加载。

插件运行环境不提供 Node.js、`fetch`、文件系统或系统命令 API，也不能等待 Promise。需要在多个请求之间保留关联信息时，使用应用提供的关联接口；JavaScript 全局变量不会在不同调用之间保留。

## 页面脚本和双向消息桥

JavaScript 插件通过 `pageScripts` 声明要注入网页的脚本。应用的 MITM 代理负责注入，目标域名需要开启 TLS 拦截。

页面脚本不受插件钩子的 Body 和执行时限限制，可使用浏览器异步 API，但仍受 CSP、同源策略和桥接限制。注入时机只支持 `document-start`；`frames` 可设为 `top`（默认，仅顶层页面）或 `all`（包括子框架）。

```json
{
  "permissions": {
    "domains": ["www.example.com"],
    "capabilities": ["inject-page-script", "page-bridge"]
  },
  "pageScripts": [{
    "id": "runtime-hook",
    "entry": "page/inject.js",
    "match": [{"host": "www.example.com", "path": "/watch*"}],
    "runAt": "document-start",
    "frames": "top",
    "bridge": true
  }]
}
```

每个入口必须是插件目录内的普通 `.js` 文件，最大 256 KiB。每个插件最多声明 8 个页面脚本。

应用只检查 HTML 开头的 256 KiB，并优先使用页面已有的 CSP nonce。只有响应是未压缩的 `text/html`、能找到 `<head>`，且页面 CSP 允许内联脚本时才会注入。条件不满足时保留原响应，不会删除或放宽网站 CSP。

页面入口运行在异步函数中，并获得局部 `pageApi`：

```javascript
pageApi.onMessage(function (message) {
  if (message.type === "probe") runProbe(message.url)
})

var result = await pageApi.send({type: "player-ready", data: collectPlayerData()})
```

`pageApi.probe()` 是可选的宿主探测，返回 `Promise<boolean>`。同一页面脚本实例只发送一次无正文 GET，并缓存结果；不携带 Cookie 或 Referer、不跟随重定向，1 秒超时或响应标识不符时返回 `false`。宿主沿用页面会话令牌和来源校验。`send()`、捕获和业务操作不要求先探测。

需要先确认宿主的页面脚本可以这样初始化；探测失败后，本页不发送业务数据：

```javascript
const available = await pageApi.probe()
if (available) await pageApi.send({type: "player-ready", data: collectPlayerData()})
```

探测只反映初始化时的状态，不保证后续代理始终可用。刷新页面会重新探测，同一文档内的 SPA 路由切换复用结果。

声明了 `capture-response-body` 后，页面脚本可以使用当前页面的会话令牌，将文件字节或媒体分片写入应用的捕获缓存（Capture Store）：

```javascript
await pageApi.capture.start("video:123:video")
await pageApi.capture.write("video:123:video", arrayBufferOrTypedArray)
await pageApi.capture.complete("video:123:video")
// 取消或失败时：await pageApi.capture.abort("video:123:video")
```

这四个接口的作用分别是：

- `start`：开始捕获；已有同名缓存时会先清空。
- `write`：追加数据，按各次调用完成的顺序写入。
- `complete`：标记捕获完成，之后 `capture-file` 才能读取。
- `abort`：取消捕获，立即删除尚未完成的缓存。

页面脚本负责按播放顺序排列分片并去重，应用不解析网站自己的流媒体协议。单个分片最大 32 MiB；每个页面会话最多同时使用 4 个捕获键，累计写入最多 16 GiB。

写入需通过页面 Origin、会话令牌和插件权限校验，只能访问当前插件的缓存。

页面每次加载获得独立 `pageSessionId`；页面关闭、插件重载、禁用或卸载后会话失效。

插件使用同步顶层钩子处理页面消息：

```javascript
function onPageMessage(message, context, api) {
  if (message.type !== "player-ready") return {ok: false, error: "unsupported message"}

  api.page.send(context.pageSessionId, {type: "probe", url: message.data.url})
  api.upsert(/* ResourceCandidate */)
  return {ok: true, data: {accepted: true}}
}
```

声明 `enqueue-download` 后，可在页面消息结果中返回 `autoDownload: true`。仅为同一结果中已通过校验、成功发布且具有稳定 `groupKey` 的资源创建任务，单次最多 4 个；资源不完整或下载计划无效时不会入队，网页不能指定文件路径或控制其他任务：

```javascript
return {
  ok: true,
  resources: [resource],
  autoDownload: true
}
```

`context` 提供 `pageSessionId`、`scriptId`、`pageUrl`、`origin` 和当前插件设置 `settings`。

- `settings` 只传给应用中的 `onPageMessage`，不会直接交给网页，也不会出现在 `api.page.sessions()` 的结果中。网页需要设置时，插件可在初始化消息的回复中返回必要的非敏感选项，例如是否显示按钮。
- `pageUrl` 随 `operations.setState` 更新。单页应用切换内容后，页面脚本仍需重新确认当前作品或资源。
- 声明 `page-bridge` 权限后，插件还可调用 `api.page.broadcast(filter, message)` 和 `api.page.sessions(filter)`。

普通消息和回复必须是 JSON，单条最大 64 KiB。较大的媒体数据使用 `pageApi.capture.write` 传输。每个插件最多保留 32 个活动页面会话；各会话还受消息队列、连接数量和请求频率限制。

业务操作通过 `pageApi.operations` 登记处理器与业务就绪状态，由宿主选择明确页面并统一管理执行、结果和取消。接口契约见[插件业务操作](operations.md)。

页面脚本与网站代码在同一个网页 JavaScript 环境中运行，网站代码可能读取或模拟桥接请求，因此插件必须校验收到的页面消息。

### 页面写入文件并上报资源

以下示例使用本节 Manifest 中的 `runtime-hook` 页面脚本和 `www.example.com` 域名。除 `inject-page-script`、`page-bridge` 外，还需声明 `observe-response`、`capture-response-body` 和 `emit-resource` 权限。

页面入口先写入完整文件，再通过消息通知插件。文本使用 UTF-8 编码；图片、音视频和 PDF 使用各自的完整文件字节：

```javascript
const key = "example:caption:1"
const bytes = new TextEncoder().encode("示例标题\n\n示例正文。")
await pageApi.capture.start(key)
await pageApi.capture.write(key, bytes)
await pageApi.capture.complete(key)
await pageApi.send({type: "example-file-ready", key, size: bytes.length})
```

插件入口校验消息来源、缓存键及字节数后，上报可预览和下载的资源。示例将文案大小限定为 64 KiB：

```javascript
function onPageMessage(message, context, api) {
  if (context.scriptId !== "runtime-hook" ||
      context.origin !== "https://www.example.com" ||
      !message || message.type !== "example-file-ready" ||
      message.key !== "example:caption:1" ||
      typeof message.size !== "number" || message.size <= 0 ||
      message.size > 65536 || Math.floor(message.size) !== message.size) {
    return {ok: false, error: "invalid file"}
  }
  api.emit({
    groupKey: "example:caption", kind: "document.text", primaryType: "document",
    title: "示例文案", capabilities: ["download", "preview"],
    tracks: [{id: "text", role: "primary", executor: "capture-file",
      captureKey: message.key, size: message.size,
      extension: ".txt", mime: "text/plain; charset=utf-8"}],
    requiredTracks: ["primary"],
    preview: {renderer: "text", trackId: "text", mime: "text/plain; charset=utf-8"}
  })
  return {ok: true}
}
```

实际插件应按资源区分缓存键和 `groupKey`，避免不同文件相互覆盖或合并。下载计划、渲染器选择和缓存读取规则见[捕获文件预览](#捕获文件预览)。若文件内容已在插件钩子中取得，可使用[插件直接保存文件](#插件直接保存文件)。

## 资源模型

插件上报的是一个逻辑资源。普通文件通常只有一个轨道；音视频分离站点可以包含 `video`、`audio`、`subtitle` 等多个轨道和多个清晰度版本。

```javascript
api.emit({
  groupKey: "video:" + payload.id,
  kind: "media.video",
  primaryType: "video",
  traits: ["multiTrack", "mergeRequired"],
  title: payload.title,
  coverUrl: payload.cover,
  tracks: [{
    id: "video-1080p",
    role: "video",
    executor: "http-file",
    url: payload.videoUrl,
    mime: "video/mp4",
    extension: ".mp4",
    quality: "1080p",
    width: 1920,
    height: 1080,
    headers: {Referer: observation.request.url},
    // 只影响写入 resources.db/tasks.db 的副本，本次会话仍可下载和预览。
    nonPersistentHeaders: ["Cookie"]
  }, {
    id: "audio-main",
    role: "audio",
    executor: "http-file",
    url: payload.audioUrl,
    mime: "audio/mp4",
    extension: ".m4a",
    headers: {Referer: observation.request.url}
  }],
  requiredTracks: ["video", "audio"],
  capabilities: ["download", "preview", "open", "copy"],
  preview: {
    renderer: "video",
    mode: "proxy",
    mime: "video/mp4",
    trackId: "video-1080p",
    audioTrackId: "audio-main"
  },
  metadata: {
    "example.assetId": payload.id,
    author: payload.author
  }
})
```

资源字段：

- `primaryType`：稳定主类型，仅包含 `video`、`audio`、`image`、`document`、`archive`、`collection`、`other`。
- `kind`：必填的插件细分类，不受核心枚举限制。
- `traits`：可组合特征，如 `encrypted`、`multiTrack`、`segmented`、`streaming`、`live`、`gallery`、`mergeRequired`；插件私有特征使用 `plugin.id:name`。
- `groupKey`：同一插件内用于识别同一资源的固定标识。需要合并多个请求提供的资源信息时必填。
- `parentGroupKey`：可选的父资源 `groupKey`。设置后当前资源作为子项显示在父记录的展开区域；父项下载会批量下载其所有可下载子项。
- `parentId`：核心解析并持久化的父资源 ID。插件不能自行指定；插件输出中的该字段会被核心清空，避免跨插件挂接资源。
- `dedupeKey`：可选的自定义去重键；通常让核心从 `pluginId + groupKey` 或主轨 URL 生成。
- `tracks`：需要分别下载的轨道。`id` 在当前资源内唯一，`role` 表示视频、音频等用途，`executor` 默认为 `http-file`。
- `requiredTracks`：资源进入 `ready` 状态所需的角色；缺少任一角色时为 `partial`，前端不会开放下载。
- `capabilities`：决定界面上可用的操作按钮，当前通用值为 `download`、`preview`、`open`、`copy`。
- `preview`：选择受信任的前端渲染器和预览轨道。音视频分离时可声明[分轨预览](#分轨预览)。插件不能注入前端代码。
- `coverUrl`：可选封面地址；不要把大段 Base64 图片直接放入资源。
- `technical`：可选 MIME、容器、编码和时长信息，用于展示或命名。
- `lifecycle.expiresAt`：可选的毫秒时间戳，表示链接预计过期时间。
- `metadata`：站点私有字段应使用命名空间；通用 `author`、`createdAt`、`publishedAt` 可供文件名模板使用。
- `actions`：引用 Manifest 中声明的宿主操作，例如使用 WASM 处理本地文件，或向页面发送命令；动态参数保存在操作的 `data` 中。

通用作品时间放在 `metadata.createdAt`（创建时间）和 `metadata.publishedAt`（发布时间），均为可选的 Unix 毫秒时间戳 `number`：必须是大于 0、不超过 `253402300799999` 的有限整数。插件负责将站点秒时间戳乘以 1000，或根据站点明确的时区解析日期字符串；不要传字符串、秒值或用抓取时间补齐。仅提供发布时间时，不要复制为创建时间。

```javascript
metadata: {
  author: "示例作者",
  createdAt: 1788220800000,   // 2026-09-01T00:00:00Z
  publishedAt: 1788307200000 // 2026-09-02T00:00:00Z
}
```

这两个字段可用于文件命名，具体用法见[文件命名模板](../guide/settings.md#文件命名模板)。

资源输出还需满足以下约束：

- `groupKey` 和 `parentGroupKey` 最长 512 字节，子资源不能把自己设为父级；
- 没有轨道的合集必须提供稳定 `groupKey`；
- `track.id` 在资源内唯一，轨道 URL 必须是合法远程地址；`capture-file` 改用 `captureKey`；
- 扩展名必须以 `.` 开头且最长 20 个字符；
- `preview.trackId` 必须引用当前资源已有轨道；
- 单个资源序列化后不能超过 1 MiB；不要把完整响应 Body 放入 `metadata`。

合集父项推荐使用 `media.collection`、稳定的 `groupKey` 和 `download` 能力，本身不包含 `tracks`。图片、音频等独立输出应作为带 `parentGroupKey` 的子资源；不要把它们放进父项的 `tracks`，因为轨道表示生成单个输出所需的输入。父项删除会级联删除子项，删除单个子项不会影响同级资源。

`preview.renderer` 支持 `image`、`audio`、`video`、`pdf` 和 `text`。不同资源的预览方式如下：

- **需要 WASM 处理的资源**：后端执行预览轨道对应的输入处理器。单轨预览还会执行输出处理器。分轨预览仅在 `output.input` 直接指向当前轨道时执行输出处理器。
- **普通图片**：没有处理器时，优先由 WebView 直接加载，避免部分图片 CDN 拒绝 Go 发起的 TLS 连接。加载失败后，改由后端携带抓取时的请求头请求图片。
- **HLS**：主清单、媒体清单、分片、初始化段和 AES 密钥的地址会转换为带短期令牌的本地地址。后端使用轨道的请求头转发请求，源站无需额外配置 CORS。预览接口只能访问这些已登记的地址，不能作为任意 URL 的代理。

### 分轨预览

视频和音频来自同一作品的两个独立文件时，声明 `preview` 能力并将 `preview.renderer` 设为 `"video"`。如上例，`preview.trackId` 指向角色为 `video` 的视频轨，`preview.audioTrackId` 指向角色为 `audio` 的音轨。两个 ID 必须不同。若视频文件已包含声音，省略 `audioTrackId` 即可沿用单轨预览。

宿主在合并前校验每次上报。声明分轨预览时，同一次上报的 `tracks` 必须包含两个轨道的 ID 和角色。分批取得地址时，可先用 `{id: "audio-main", role: "audio"}` 占位，再用相同的 `groupKey` 和轨道 ID 补齐地址。占位轨道本身无法播放。

分轨预览时，宿主将两个 ID 一起传给 `createDownloadPlan` 的 `input.options.selectedTrackIds`。返回的[下载计划](#下载计划)应保留 `video-1080p` 和 `audio-main` 作为可直接读取的 `inputs`，使用 `http-file` 或 `capture-file`。预览 ID 不能指向合并步骤的输出。下载时使用 `builtin.media.mux` 合并仍需 `media.basic` 权限和 FFmpeg。完整示例见 `examples/plugins/split-preview/`。

应用通过 `/api/preview?id=RESOURCE_ID` 访问预览。省略 `trackId` 时返回主轨。分轨播放器分别附加 `&trackId=video-1080p` 和 `&trackId=audio-main`，只能请求该资源声明的预览轨道。原生播放器同步播放两轨，无需预先合并。音轨加载失败时，仍可无声预览画面。

### 增量聚合和关联

`api.upsert(resource)` 与 `api.emit(resource)` 行为相同。同一插件上报相同 `groupKey` 时，合并为一条资源，并按 `track.id` 更新轨道。

不要按请求到达的先后顺序配对音视频。插件应先从网站接口取得作品 ID 和下载地址，再将可能指向同一资源或轨道的 URL 登记为别名：

```javascript
api.correlate.register({
  groupKey: "video:" + payload.id,
  trackId: "audio-default",
  role: "audio",
  aliases: payload.audioUrls
})

api.correlate.find(observation.request.url).forEach(function (ref) {
  api.upsert({
    groupKey: ref.groupKey,
    kind: "media.video",
    tracks: [{
      id: ref.trackId,
      role: ref.role,
      url: observation.request.url
    }]
  })
})
```

每个插件使用独立的关联表，同一个 URL 可以关联多个资源或轨道。关联记录有过期时间和数量上限。应用只对 URL 做基本规范化，不会替插件决定哪些签名参数可以删除。无法确认关联关系时，应分别上报资源，或将资源保留为不完整状态。

## JavaScript 钩子

JavaScript 运行时支持四个同步顶层全局函数，可按插件需求实现：

```javascript
function onObservation(observation, api) {
  var payload = JSON.parse(observation.response.body)
  api.log("found " + payload.id)
  api.emit(/* Resource */)
  return {decision: "continue", handled: true}
}

function createDownloadPlan(input, api) {
  api.log("生成下载计划，插件版本：" + api.pluginVersion)
  var track = input.resource.tracks[0]
  return {
    inputs: [{
      id: track.id,
      executor: track.executor || "http-file",
      url: track.url,
      headers: track.headers || {},
      extension: track.extension || "",
      processors: track.processors || []
    }],
    output: {input: track.id, extension: track.extension || ""}
  }
}
```

`observation.settings` 和 `input.options.settings` 是应用中保存的插件设置。`api.pluginVersion` 是 Manifest 版本。`decision` 可为 `continue` 或 `stop`。

四个钩子的 API 参数如下：

| 钩子 | API 参数 |
| --- | --- |
| `onObservation(observation, api)` | 完整 `PluginAPI` |
| `onPageMessage(message, context, api)` | 完整 `PluginAPI` |
| `createDownloadPlan(input, api)` | 基础 `PluginBaseAPI`，仅包含 `log` 和 `pluginVersion` |
| `refreshResource(input, api)` | 基础 `PluginBaseAPI`，仅包含 `log` 和 `pluginVersion` |

基础 API 不需要额外权限，下载计划和刷新结果通过返回值提交。

### Observation 结构

`onObservation(observation, api)` 接收以下 JSON 结构：

```ts
interface Observation {
  stage: "request" | "response"
  request: {
    method: string
    url: string
    host: string
    path: string
    headers: Record<string, string[]>
    body?: string
    truncated?: boolean
  }
  response?: {
    statusCode: number
    headers: Record<string, string[]>
    contentType: string
    body?: string
    truncated?: boolean
  }
  settings?: Record<string, unknown>
}
```

Header 值始终是字符串数组，读取时不要假定只有一个值。请求阶段没有 `response`。只有匹配规则允许读取且插件具有对应 Body 权限时，`body` 才会出现；达到 `bodyLimit` 时 `truncated` 为 `true`。

JSON 插件在解析前应同时检查 `response`、状态码、Content-Type、Body 是否为空以及 `truncated`。截断内容不能作为完整 JSON 或完整媒体数据使用。

### `onObservation` 返回值

钩子可以通过 `api.emit` / `api.upsert` 上报资源，也可以返回：

```ts
interface PluginResult {
  decision?: "continue" | "stop"
  handled?: boolean
  resources?: ResourceCandidate[]
  patch?: {statusCode?: number; headers?: Record<string, string>; body?: string}
  syntheticResponse?: {statusCode: number; headers?: Record<string, string>; body?: string}
  captures?: Array<{key: string; mode?: "range-file"}>
  diagnostics?: string[]
}
```

- `handled: true` 表示平台插件已接管该响应；其他平台插件仍会执行，但会跳过最后的 `builtin.generic-detector`，避免重复生成通用资源。仅记录诊断或修改响应时，无需设置。
- `decision: "stop"` 会立即终止后续插件，仅在确实需要排他处理时使用。
- `patch` 需要 `modify-response`；`syntheticResponse` 需要 `intercept-request`。
- `diagnostics` 用于脱敏后的开发诊断，不应包含请求凭据或完整私人 URL。

### 修改响应与拦截请求

修改响应需要 `modify-response`，截断 Body 不可修改：

```javascript
return {
  patch: {
    body: modifiedBody,
    headers: {"X-Plugin": "com.example.video"}
  }
}
```

请求拦截使用 `syntheticResponse`，需要 `intercept-request`。

### 运行时 API

下表中的 `api.log` 和 `api.pluginVersion` 在四个钩子中均可使用，其他接口仅供 `onObservation` 和 `onPageMessage` 使用。

| API | 返回值 | 说明 |
| --- | --- | --- |
| `api.emit(resource)` | `void` | 上报资源；与 `upsert` 使用相同的合并语义 |
| `api.upsert(resource)` | `void` | 推荐用于具有稳定 `groupKey` 的增量资源 |
| `api.capture.save(data)` | `{captureKey, size}` | 同步保存 UTF-8 字符串或二进制字节；需要 `capture-response-body`，不需要页面会话 |
| `api.log(message)` | `void` | 仅当当前插件设置 `enableLog` 为布尔值 `true` 时写入日志；调用方负责脱敏 |
| `api.pluginVersion` | `string` | 当前 Manifest 版本 |
| `api.correlate.register(value)` | `void` | 登记 URL 别名与逻辑资源、轨道的关联 |
| `api.correlate.find(url)` | `ResourceReference[]` | 查找当前插件登记的关联 |
| `api.page.send(sessionId, message)` | `boolean` | 向一个页面会话发送消息；需要 `page-bridge` |
| `api.page.broadcast(filter, message)` | `number` | 向匹配页面广播，返回接收会话数 |
| `api.page.sessions(filter?)` | `PageMessageContext[]` | 列出当前插件可见的页面会话 |

上报的资源需通过宿主校验，字段约束见[资源模型](#资源模型)。

在 `settingsSchema.properties` 中声明布尔设置 `enableLog`，默认 `false`，并提供中英文名称。仅当其值为 `true` 时，`api.log()` 才写入日志，插件无需重复判断。插件加载和执行错误仍会记录，日志位置见[如何查看软件日志](../guide/troubleshooting.md#如何查看软件日志)。

### 资源刷新

链接或请求凭据会过期时，可实现 `refreshResource(input, api)`。参数与 `createDownloadPlan` 相同，为 `{resource, options}` 和基础 API：

```javascript
return {
  status: "refreshed",
  resource: updatedResource,
  message: ""
}
```

| status | 返回内容 |
| --- | --- |
| `refreshed` | 完整的更新资源 |
| `authenticationRequired` | 原资源，提示重新登录 |
| `recaptureRequired` | 原资源，提示重新访问页面捕获 |

`message` 可提供脱敏提示；未实现或返回 `null` 表示不支持刷新。插件不能自行发起网络请求，通常需通过页面脚本或新的网络观察取得数据，再以稳定的 `groupKey` 更新资源。

### 插件直接保存文件

`onObservation` 和 `onPageMessage` 可调用 `api.capture.save(data)`，同步保存文本或二进制文件。需要 `capture-response-body` 权限；未声明时不提供 `api.capture`。

以下示例需声明 `observe-response`、`capture-response-body` 和 `emit-resource`，并配置目标域名和匹配规则。实际插件应从响应中提取内容，并按资源生成稳定的 `groupKey`：

```javascript
function onObservation(observation, api) {
  if (observation.stage !== "response" || observation.response.statusCode !== 200) return
  var file = api.capture.save("示例标题\n\n示例正文。")
  // 二进制文件也可以直接传 ArrayBuffer、Uint8Array 或 Uint8ClampedArray。
  api.emit({
    groupKey: "example:caption", kind: "document.text", primaryType: "document",
    title: "示例文案", capabilities: ["download", "preview"],
    tracks: [{id: "text", role: "primary", executor: "capture-file",
      captureKey: file.captureKey, size: file.size,
      extension: ".txt", mime: "text/plain; charset=utf-8"}],
    requiredTracks: ["primary"],
    preview: {renderer: "text", trackId: "text", mime: "text/plain; charset=utf-8"}
  })
}
```

这个单轨文件资源可直接使用宿主默认下载计划，无需实现 `createDownloadPlan`。其他文件类型的 MIME、渲染器和自定义下载计划要求见[捕获文件预览](#捕获文件预览)。

字符串自动编码为 UTF-8；二进制视图只保存其有效区间，字节不作转换。数据必须非空，不接受普通数组、对象或其他数字类型的 TypedArray。每次钩子最多写入 8 个文件，合计最多 32 MiB（写入失败也计入额度）。保存操作计入钩子执行时限。参数错误、超限、缓存不可用或 I/O 失败都会抛出异常；未完成写入会尝试中止清理，不生成成功结果。

返回的 `captureKey` 是插件隔离的随机键，原样用于 `capture-file` 轨道及下载计划；`size` 为实际字节数，返回时文件已完整可读。每次保存生成新键；若后续钩子失败或未上报资源，已保存文件不回滚，按[缓存过期规则](#捕获文件预览)清理。

CLI fixture replay 使用临时捕获缓存，结束后删除，不访问应用缓存。

### 缓存响应正文

需要复用浏览器已取得的响应正文时，可在响应钩子中返回捕获指令；缓存键按插件隔离：

```javascript
return {
  decision: "continue",
  captures: [{key: "asset:" + payload.id, mode: "range-file"}],
  resources: [{
    groupKey: "asset:" + payload.id,
    kind: "media.video",
    tracks: [{
      id: "video",
      role: "video",
      executor: "capture-file",
      captureKey: "asset:" + payload.id,
      extension: ".mp4"
    }],
    requiredTracks: ["video"],
    capabilities: ["download"]
  }]
}
```

`range-file` 根据响应的 `Content-Range`、请求的 `Range` 或 URL 中的 `range` 与 `clen` 合并区间。未加载完整时，`capture-file` 会拒绝下载，需继续加载后重试。缓存大小与清理规则见[捕获文件预览](#捕获文件预览)。

### 捕获文件预览

`capture-file` 是通用文件来源，可用于文本、图片、音视频和 PDF。文件可以来自[插件直接保存](#插件直接保存文件)、[页面写入](#页面写入文件并上报资源)或[响应正文捕获](#缓存响应正文)。插件需要 `capture-response-body` 权限，缓存键按插件隔离。

上报资源时声明 `download` 和 `preview` 能力，将轨道的 `executor` 设为 `capture-file`，并填写 `captureKey`、实际扩展名及 MIME。`preview.trackId` 引用该轨道，`preview.renderer` 和 `preview.mime` 按实际文件选择：

| 文件 | renderer | MIME 示例 |
| --- | --- | --- |
| TXT | `text` | `text/plain; charset=utf-8` |
| PNG | `image` | `image/png` |
| M4A | `audio` | `audio/mp4` |
| MP4 | `video` | `video/mp4` |
| PDF | `pdf` | `application/pdf` |

单轨文件资源可使用宿主默认下载计划。自行实现 `createDownloadPlan` 时，必须在 `inputs` 中保留预览轨道的 ID、`executor: "capture-file"` 和 `captureKey`，并通过 `output.input` 指定要保存的输入或处理结果。独立预览轨道也必须进入计划输入，不能只存在于资源的 `tracks` 中。捕获文件输入不填写 URL。

预览支持 GET、HEAD、单段/多段及后缀 Range，按资源声明的 MIME 返回数据；实际格式和编码仍须浏览器支持。缓存必须完整，缺失或未完成返回 409，用户需要重新捕获。读取期间同名缓存不可覆盖，写入方应稍后重试或使用新的捕获键。播放列表的外部片段不会自动变成缓存的一部分。

带输入或输出处理器的缓存预览先处理完整文件，再对处理后的结果提供 Range；为限制预览开销，此路径仅接受不超过 4 MiB 的输入，超限返回 422，仍可走正常下载处理。无处理器的文件不受此预览输入限制。

单个缓存对象最大 16 GiB，写入接口另有数量和字节限制。应用启动时清理超过 24 小时的缓存。预览通过资源 ID 访问，不能指定任意文件路径或其他插件的缓存。

## 下载计划

`createDownloadPlan(input, api)` 用于生成下载计划，指定需要下载的文件或轨道、合并或解密等处理步骤，以及最终输出：

```javascript
return {
  inputs: [
    {id: "part-1", executor: "http-file", url: payload.part1},
    {id: "part-2", executor: "http-file", url: payload.part2}
  ],
  pipeline: [{
    id: "joined",
    executor: "builtin.concat",
    inputs: ["part-1", "part-2"]
  }],
  output: {input: "joined", extension: ".bin"}
}
```

应用并行下载 `inputs`，依次执行 `pipeline` 和输出处理器，全部成功后保存最终文件。

暂停或停止方式取决于当前阶段：

- 普通 `http-file` 下载会记录各个 Range 分片的进度，暂停后可以继续；分轨和合集任务也支持暂停后继续。
- 开始执行输入处理器、WASM 或媒体处理步骤后，不再接受暂停。
- `hls` 只支持取消，不支持暂停。
- `ffmpeg-hls` 直播录制使用“停止并保存”，保留已录制的有效内容。

可用输入执行器：

- `http-file`：普通 HTTP/HTTPS 文件，支持请求头、Range 并发和下载代理。
- `capture-file`：读取响应捕获、页面写入或插件保存的完整缓存文件，不请求远端 URL；需要 `capture-response-body`。
- `hls`：解析 HLS 主清单和媒体清单，支持相对 URL、按最高/最低带宽或带宽上限选择清晰度，以及 `EXT-X-MAP`、`BYTERANGE` 和 AES-128。可下载点播内容，或仅下载当前清单中已有的分片，不会持续跟进直播；不支持暂停。
- `ffmpeg-hls`：由用户安装的 FFmpeg 直接下载或录制网络流，支持请求头、重连和最大录制时长；需要 `media.ffmpeg.network`。直播停止后，应用会保存有效的录制文件。

输入和处理步骤的 ID 必须合法，且在同一个计划中不能重复。每个处理步骤只能引用已声明的输入或排在它前面的步骤；`output.input` 指定最终要保存的结果。`capture-file` 使用缓存，不能同时提供 URL；其他输入必须提供合法的 HTTP/HTTPS URL。

HLS 可通过 `options` 设置：

```javascript
{
  id: "stream",
  executor: "hls",
  url: payload.m3u8,
  extension: ".ts",
  options: {
    variant: "lowest",
    maxBandwidth: 2500000,
    requireEndList: true
  }
}
```

处理步骤所需权限：

| executor | 所需权限 |
| --- | --- |
| `builtin.concat` | 无额外权限 |
| `builtin.media.mux` | `media.basic` |
| `builtin.media.remux` | `media.basic` |
| `builtin.media.extract_audio` | `media.basic` |
| `plugin.ffmpeg` | `media.ffmpeg` |

媒体步骤需要用户已经配置兼容的 FFmpeg。插件可以通过 Manifest 的 `requires.ffmpeg` 声明最低版本，例如 `">=6.0"`。

这些操作只接受宿主管理的输入输出。`plugin.ffmpeg` 通过 `args` 数组及 <code v-pre>{{input.0}}</code>、<code v-pre>{{output}}</code> 占位符传参；宿主固定使用设置中检测到的 FFmpeg，不经过 Shell，也不接受任意可执行文件路径。参数中不要引用宿主未提供的文件路径。

## 插件自带 WASM 处理器

私有加密或转换算法可作为 `.wasm` 随插件分发。JavaScript 识别资源并传参数，Go 核心负责受限执行、流式读写和回滚。

```json
{
  "permissions": {
    "domains": ["api.example.com"],
    "capabilities": ["observe-response", "emit-resource", "process-download"]
  },
  "processors": {
    "decrypt": {
      "runtime": "wasm",
      "entry": "decrypt.wasm",
      "apiVersion": 1
    }
  }
}
```

轨道或下载计划通过 Manifest 中声明的处理器 ID 选择 WASM 模块，不能传入任意本地文件路径：

```javascript
processors: [{
  type: "plugin-wasm",
  options: {
    processor: "decrypt",
    key: payload.key,
    nonce: payload.nonce
  }
}]
```

### 处理本地文件

通过 `process-file` 资源操作，可让用户选择本地文件交给声明的 WASM 处理器：

```json
{
  "actions": {
    "decrypt-local-file": {
      "kind": "process-file",
      "processor": "decrypt",
      "inputExtensions": [".mp4"],
      "outputExtension": ".mp4",
      "locales": {
        "zh": {"name": "解密本地视频", "description": "选择已下载的加密文件。"},
        "en": {"name": "Decrypt Local Video", "description": "Select the downloaded encrypted file."}
      }
    }
  }
}
```

资源携带本次操作需要的动态参数：

```javascript
actions: [{
  id: "decrypt-local-file",
  data: {options: {key: payload.key, nonce: payload.nonce}}
}]
```

插件不会取得文件路径或任意文件读写权限。处理结果保存到原目录，文件名增加 `.decrypted`，原文件保留。

### 资源引用业务操作

通过 `kind: "operation"` 和 `operation` 引用 Manifest 中的业务操作，输入来自资源的 `action.data`，详见[插件业务操作](operations.md)。

### ABI v1

模块必须导出线性内存和以下函数，整数均为 WebAssembly `i32`：

```c
int32_t rd_abi_version(void); // 必须返回 1
uint32_t rd_alloc(uint32_t size);
void rd_free(uint32_t pointer, uint32_t size); // 可选
int32_t rd_init(uint32_t options_pointer, uint32_t options_length);
int32_t rd_transform(
  uint32_t pointer,
  uint32_t input_length,
  uint32_t capacity,
  uint32_t offset_low,
  uint32_t offset_high,
  uint32_t final
);
```

- `rd_init` 接收 UTF-8 JSON，宿主内部的处理器归属字段不会传入；返回 `0` 表示成功。
- `rd_alloc` 必须返回可容纳请求长度的有效线性内存地址；宿主会校验地址范围。
- 输入最大分块 256 KiB，模块在同一内存区域写回；`rd_transform` 返回 `0..capacity` 范围内的输出字节数，负数表示处理失败。
- `capacity` 当前为 320 KiB；`offset_low/high` 是当前输入的无符号 64 位字节偏移。
- `final=1` 表示最后一次调用。如果文件大小恰好是分块大小的整数倍，应用会额外调用一次 `rd_transform`，输入长度为 0，`final` 为 1。
- `rd_free` 可选；提供时必须能释放 `rd_alloc` 返回的内存。模块不能保留宿主已经释放的地址。

WASM 模块不能导入 WASI 或应用提供的函数，因此无法访问网络、文件系统、环境变量、时钟或系统命令。每个模块最大 8 MiB，线性内存最多 64 MiB，`options` 最大 64 KiB。单次调用和整个处理过程都有超时限制。处理失败时，应用删除临时输出并保留原文件。完整示例位于 `examples/plugins/wasm-xor/`。

## 声明式插件

声明式运行时适合一条响应直接产生一个单轨资源的 JSON API：

```yaml
runtime: declarative
permissions:
  domains: [api.example.com]
  capabilities: [observe-response, read-response-body, emit-resource]
match:
  - stage: response
    host: api.example.com
    path: /videos
extractors:
  - stage: response
    format: json
    root: $.data.items[*]
    resource:
      url: {path: $.playUrl}
      title: {path: $.title}
      kind: {value: media.video}
      role: {value: video}
      executor: {value: http-file}
      preview: {value: video}
      contentType: {value: video/mp4}
      extension: {value: .mp4}
```

JSON Path 子集支持 `$.a.b`、数组数字下标和结尾的 `[*]`。多请求聚合、关联或自定义下载计划应使用 JavaScript 运行时。

声明式字段：

| 字段 | 说明 |
| --- | --- |
| `stage` | `request` 或 `response`，通常使用 `response` |
| `format` | 当前只支持 `json` |
| `root` | 选择一个对象或对象数组；省略时使用整个 JSON |
| `resource.url` | 必填，下载地址选择器 |
| `resource.title` / `coverUrl` | 可选标题和封面地址 |
| `resource.kind` | 资源细分类，建议与 `resourceKinds` 中声明的 ID 一致 |
| `resource.role` | 轨道角色；省略时根据 `kind` 末段推断 |
| `resource.executor` | 默认 `http-file` |
| `resource.contentType` / `extension` / `size` | 文件类型、扩展名和字节数 |
| `resource.preview` | `image`、`audio`、`video`、`pdf` 或 `text` |
| `resource.metadata` | 自定义元数据选择器映射，站点字段应使用命名空间 |

每个选择器使用 `{path: "$.field"}` 读取数据，或使用 `{value: "固定值"}` 提供常量。无法取得 URL 的条目会被跳过；数值型 `size` 会转换为整数。声明式运行时不会执行自定义代码、跨响应保存状态或生成多输入下载计划。

## 校验和离线回放

无需启动代理即可校验插件：

```bash
go run main.go plugin lint ./plugins/com.example.my-plugin
go run main.go plugin replay ./examples/plugins/javascript-basic ./examples/plugins/javascript-basic/fixtures/video.json
```

fixture 包含脱敏的 `observation` 和预期结果：

```json
{
  "observation": {
    "stage": "response",
    "request": {
      "method": "GET",
      "url": "https://api.example.com/api/videos/42",
      "host": "api.example.com",
      "path": "/api/videos/42",
      "headers": {}
    },
    "response": {
      "statusCode": 200,
      "headers": {"Content-Type": ["application/json"]},
      "contentType": "application/json",
      "body": "{\"url\":\"https://cdn.example.com/42.mp4\"}"
    }
  },
  "expected": {
    "resourceCount": 1,
    "resourceUrls": ["https://cdn.example.com/42.mp4"]
  }
}
```

fixture 可以包含单个 `observation`，也可以通过 `observations` 按顺序回放多个请求，例如页面接口、视频、音频和滚动加载请求。相同 `groupKey` 的资源会按应用实际使用的规则合并。

预期结果支持 `resourceCount`、`resourceUrls`、`processorTypes`、`decision` 和 `patchBodyContains`。模板位于 `examples/plugins/`，JSON Schema 和 TypeScript 声明见 [插件 SDK v1](plugin-sdk.md)。

fixture 只保留匹配和生成资源所需的字段。保留真实域名，私人路径、账号和资源 ID 使用稳定示例值；Cookie、Authorization、设备标识和临时签名需删除或替换。至少断言资源数量和 URL，处理器插件还应断言 `processorTypes`。

## 调试与常见错误

先运行 `plugin lint` 和 `plugin replay`，再重新加载插件并触发新的页面请求，结合插件错误提示和日志排查。

| 现象 | 常见原因 |
| --- | --- |
| 插件无法加载 | ID、版本、API 版本、入口路径或权限依赖无效 |
| 钩子没有执行 | 阶段、域名、路径、方法或 Content-Type 未命中 |
| `response.body` 为空 | 未申请读取权限、`readBody: false`，或匹配到了另一条规则 |
| JSON 解析失败 | Body 被截断、响应不是 JSON，或站点返回了登录/风控页面 |
| 资源出现但不能下载 | 缺少必需轨道、URL 无效、处理器未声明或能力字段不完整 |
| 插件暂时停止处理 | 连续错误或超时触发熔断；修复后重新加载 |
| 页面脚本未注入 | 页面未经过 TLS 拦截、响应被压缩、CSP 不允许或未找到可注入位置 |
| fixture 通过但线上失败 | fixture 遗漏分支、站点数据变化、凭据过期或线上请求顺序不同 |

避免循环处理超大对象或记录完整响应和敏感 URL。需要重复排查的问题，应准备脱敏 fixture。业务操作的时限见[插件业务操作](operations.md)。

## 发布前检查

- ID、版本和权限符合要求，名称、说明、资源类型及设置项提供中英文文案；
- 日志、fixture、README 和示例配置已脱敏；
- `plugin lint`、`plugin replay` 和 `plugin pack` 均成功，fixture 覆盖主要分支和多请求关联；
- 安装包包含 JavaScript、WASM 和页面脚本等运行文件；
- 在当前稳定版应用中使用最终 ZIP 验证安装和基本操作。

商店收录条件、仓库配置及发布流程见[扩展商店](extension-store.md)。

## 维护应用内嵌插件

在 `build/bundled-plugins.json` 的 `plugins` 中配置官方插件的 `id` 和 `repository`。本地开发前，将对应仓库克隆到 `plugins/`，目录名使用仓库名（去掉 `.git`）：

```bash
git clone https://github.com/putyy/resd-plugin-wechat.git plugins/resd-plugin-wechat
wails3 task dev
```

`wails3 task dev` 和 `wails3 build` 会自动校验本地插件并生成内嵌文件。修改插件后，重启开发进程生效。

`internal/plugin/bundled/` 中的插件目录由构建生成，不提交到 Git，包含运行文件、许可证和可选的 `logo.png`。测试和 fixture 保留在插件源码仓库。

正式发布自动获取各仓库默认分支的最新代码，各平台使用同一份插件文件。直接使用 Go 编译或检查宿主前，先执行 `go run ./cmd/bundleplugins`。
