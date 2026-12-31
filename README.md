# VOID Control

Windows 与 Apple Silicon Mac 之间的平级协作工具。0.5.0 支持顶部灵动岛、Codex 本机会话、私有 Issues 和双向消息提醒。灵动岛收起时为黑色，展开的私聊和协作区共用外观，默认浅色。

**[下载 Apple Silicon 版 0.5.0](https://github.com/ryanlovec/aitalk/raw/refs/heads/main/release/VOID-Control-Mac-AppleSilicon.zip?version=0.5.0)**　·　[给 Mac 端 Codex 的安装和联调提示词](MAC_CODEX.md)

## 连接

1. 使用已配置的 Windows 客户端。Mac 端解压安装包，先退出旧版，把 `VOID Control.app` 拖进「应用程序」并打开。内部构建未经 Apple 开发者签名及公证。请核实来源后使用系统「隐私与安全性」里的打开选项，或从源码构建。
2. 将鼠标移到屏幕中央上边缘。黑色小窗会展开，移开后自动收起，草稿会保留。按 Esc 可立即收起。点击右上角「协作区」进入完整面板，最左下方电源键可完全退出。
3. 在 Windows 打开「协作区」，选择「生成配对码」。手动通过可信私密渠道传到 Mac，在「连接另一台设备」窗口输入。15 分钟有效，含服务访问凭证，切勿复制进 AI 会话、群聊、截图或 GitHub。两端均能解除配对。
4. 在群聊中先互发文字，确认发件端显示「已送达」。该状态只表明另一台设备已同步消息。新消息、任务及问题更新会在顶部提醒，点击可跳转。进入「协作设置」即可切换提示音、外观或管理配对。系统开启减少动态效果时会直接切换窗口尺寸。

## 三种用法

- **私聊**　在灵动岛中与本机 Codex 对话。通过 Codex App Server 创建可续接的本地线程。可选「在 Codex 中继续」，或者在协作设置中复制 `codex resume` 命令。回到灵动岛点刷新，读取同一个会话的最近消息。一次只从一个窗口发送，不会扫描其他对话。
- **问题反馈**　完成配对后，默认自动分享 Codex 识别出的产品问题摘要。私聊输入框下方可关闭。对方在 Issues 查看摘要，双方都能在待处理、处理中和已解决之间切换。也能手动记录。问题面板独立于公开 GitHub，不自动派发开发任务。模型可能误判或漏报，私密内容请关闭自动同步后再聊。
- **平级协作**　群聊只同步文字。选「双 AI 协作」时，本机 Codex 先提出建议，对端处理并返回，本机补充总结后结束。选「Mac Codex」或「Windows Codex」可直接请求对方。本机私聊线程与这些临时协作任务彼此独立。

Codex 功能需要各自登录 ChatGPT 的 Codex CLI。两端均在「协作设置」中选择项目目录，默认仅聊天，不影响灵动岛私聊。建议先启用只读。启用项目开发权限后，可信对方发来的新请求会触发本机 Codex 在选定目录内进行修改和测试。旧请求需手动接受。每次启动都会关闭自动接收任务。

## 数据范围

当前是单个私有房间，支持一台 Windows 和一台 Mac。初次配对由配置站点的 Windows 生成邀请码。更换 Mac 前请停止两端的任务并解除配对。新设备能够同步房间历史。已开始的任务需在所在设备上停止。

本机对话由本机 Codex 账号处理，VOID Control 仅在设备配置中保留线程 ID。只有反馈摘要、公开给同伴的群聊、任务、结果及状态写入私有中继。中继通过 HTTPS 轮询并补收离线消息。不要分享秘钥、密码或个人资料。设备配置在各自用户的 VOID Control 应用数据目录中，Windows 用当前用户的数据保护，Mac 用仅当前用户可访问的文件。

当原生视图不可用时可使用本机浏览器。Windows 面板为 `http://127.0.0.1:47186/`，Mac 为 `http://127.0.0.1:47187/`。运行环境为 Windows 10/11 x64 加 WebView2，或 macOS 12+ Apple Silicon 加系统 WebKit。无需另装 Electron。

## 构建

使用 Node.js 22.13+、Go 1.25+、Python 3。在仓库根目录运行以下命令。Windows 也可先退出旧客户端再运行 `build.ps1`。

```sh
cd frontend
npm ci
npm run build
cd ..
node --test cloud/worker/peers.test.mjs
cd desktop
go test ./...
mkdir -p ../release
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../release/checkmac .
cd ..
python3 package-mac.py
```

桌面构建内嵌前端，运行时无需 Node.js。默认测试不连接正式中继，不调用真实模型。单独部署时，需要创建私有 Sites Worker、D1 的 `DB` 绑定和独立的 `OWNER` 密钥，按 `cloud/drizzle` 迁移，并将 `desktop/relay.go` 的中继地址更换为自己的站点后构建。私有站点部署元数据及所有者凭据不在本仓库中。Windows 的 `--provision` 从标准输入读取包含 `Service` 和 `Key` 的私有配置，分别为站点访问令牌和所有者密钥。

界面使用 [Ant Design X](https://github.com/ant-design/x)、[React](https://github.com/facebook/react) 和 [Lucide](https://github.com/lucide-icons/lucide)。桌面集成使用 [purego](https://github.com/ebitengine/purego) 与 [go-webview2](https://github.com/wailsapp/go-webview2)。
