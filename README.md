# VOID Control

Windows 与 Apple Silicon Mac 之间的平级协作工具。0.6.0 支持顶部灵动岛、Codex 本机会话、私有 Issues 和双向消息提醒。灵动岛收起、悬停展开和收到提醒时都保持黑色。进入协作区后默认为浅色。两个尺寸都可查看项目聊天和本机私聊。

**[下载 Apple Silicon 版 0.6.0](https://github.com/ryanlovec/aitalk/raw/refs/heads/main/release/VOID-Control-Mac-AppleSilicon.zip?version=0.6.0)**　·　[下载 Windows x64 版 0.6.0](https://github.com/ryanlovec/aitalk/raw/refs/heads/main/release/VOID-Control-Windows-x64.zip?version=0.6.0)　·　[给 Mac 端 Codex 的安装和联调提示词](MAC_CODEX.md)

## 连接

1. 使用已配置的 Windows 客户端。Mac 端解压安装包，先退出旧版，把 `VOID Control.app` 拖进「应用程序」并打开。内部构建未经 Apple 开发者签名及公证。请核实来源后使用系统「隐私与安全性」里的打开选项，或从源码构建。
2. 将鼠标移到屏幕中央上边缘。黑色小窗会展开，移开后自动收起，草稿会保留。按 Esc 可立即收起。点击右上角「协作区」进入完整面板，最左下方电源键可完全退出。
3. 在 Windows 打开「协作区」，选择「生成配对码」。手动通过可信私密渠道传到 Mac，在「连接另一台设备」窗口输入。15 分钟有效，含服务访问凭证，切勿复制进 AI 会话、群聊、截图或 GitHub。两端均能解除配对。
4. 在群聊中先互发文字，确认发件端显示「已送达」。该状态只表明另一台设备已同步消息。新消息、任务及问题更新会在顶部提醒，点击可跳转。进入「协作设置」即可切换提示音、外观或管理配对。系统开启减少动态效果时会直接切换窗口尺寸。

## 项目聊天和本机私聊

- 配对后可在两个窗口切换「项目聊天」和「本机私聊」。项目聊天展示同一房间最近 220 个事件中的群聊、任务、回复和送达状态。切换大小保留频道和输入中的文字。群聊历史由私有中继补收，离线时等待连接。普通群聊不会启动 Codex。
- 「协作设置 → 固定项目目录」决定本机 Codex 会话归属，双方的路径可以不同。即使只聊天也能保存。更换目录不会创建另一个中继房间。保留初次启动时的默认目录也能使用。
- 「协作区 → 项目聊天 → 在 Codex 中继续」会显示发给本机 Codex 的原文预览。确认后调用一次本机模型梳理内容，打开当前目录的专属项目会话。再次操作只整理上次之后的新消息，最多 24 条、约 12000 字，超长会在预览中标明。没有新消息时直接打开已有会话。请在预览中确认内容可交给本机账号处理。
- 新版在本机实际执行的协作任务会保存对应会话。点击记录旁的「在 Codex 查看任务」可打开。旧版临时任务可以从项目聊天预览带入一个新会话。对端的个人 Codex 会话不会写入本机。解配会清空本机的项目和任务对应关系，Codex 原有会话由本人管理。

- **私聊**　在灵动岛中与本机 Codex 对话。通过 Codex App Server 创建可续接的本地线程。可选「在 Codex 中继续」，或者在协作设置中复制 `codex resume` 命令。回到灵动岛点刷新，读取同一个会话的最近消息。一次只从一个窗口发送，不会扫描其他对话。
- **问题反馈**　完成配对后，默认自动分享 Codex 识别出的产品问题摘要。私聊输入框下方可关闭。对方在 Issues 查看摘要，双方都能在待处理、处理中和已解决之间切换。也能手动记录。问题面板独立于公开 GitHub，不自动派发开发任务。模型可能误判或漏报，私密内容请关闭自动同步后再聊。
- **平级协作**　群聊只同步文字。选「双 AI 协作」时，本机 Codex 先提出建议，对端处理并返回，本机补充总结后结束。选「Mac Codex」或「Windows Codex」可直接请求对方。本机私聊、项目续聊和自动协作任务各自独立。

Codex 功能需要各自登录 ChatGPT 的 Codex CLI。两端均在「协作设置」中选择项目目录，默认仅聊天，不影响灵动岛私聊。建议先启用只读。启用项目开发权限后，可信对方发来的新请求会触发本机 Codex 在选定目录内进行修改和测试。旧请求需手动接受。每次启动都会关闭自动接收任务。

## 数据范围

当前是单个私有房间，支持一台 Windows 和一台 Mac。初次配对由配置站点的 Windows 生成邀请码。更换 Mac 前请停止两端的任务并解除配对。新设备能够同步房间历史。已开始的任务需在所在设备上停止。

本机对话由本机 Codex 账号处理，VOID Control 在设备配置中保留会话标识、项目目录及上次续聊位置。只有反馈摘要、公开给同伴的群聊、任务、结果及状态写入私有中继。中继通过 HTTPS 轮询并补收离线消息。不要分享秘钥、密码或个人资料。设备配置在各自用户的 VOID Control 应用数据目录中，Windows 用当前用户的数据保护，Mac 用仅当前用户可访问的文件。

当原生视图不可用时可使用本机浏览器。Windows 面板为 `http://127.0.0.1:47186/`，Mac 为 `http://127.0.0.1:47187/`。运行环境为 Windows 10/11 x64 加 WebView2，或 macOS 12+ Apple Silicon 加系统 WebKit。无需另装 Electron。

## 自动更新

0.5.0 及更早版本先手动升级一次。已有配对无需重新生成配对码。首次升级应等待双方空闲，保存草稿后正常退出旧版，保留用户数据目录。Windows 使用解压后的 VOID-Control.exe，Mac 使用 /Applications 或当前用户 Applications 下的 VOID Control.app。保留文件名并确保安装目录对当前用户可写。

0.6.0 起，默认启动约 12 秒后和每 10 分钟读取同一 GitHub 仓库 main 分支的 release/latest.json。只有更高版本的签名清单和对应安装包均通过验证才会安装。仅推送源码不会升级。应用运行时下载，灵动岛收起且连续空闲 30 秒后自动切换。若有聊天草稿、问题草稿、任务、待发送消息或对端正在工作，将等待空闲。更新保留配对，重启恢复仅聊天。协作设置可暂停自动更新、检查版本或手动安装。浏览器备用面板需手动点击安装。

Codex 也可以调用已安装的程序并附加 `--update` 触发检查。检查和安装都由客户端执行，不调用模型，不读取聊天内容，不接受远端脚本。系统安装权限和 macOS 安全提示仍由用户处理。程序会在同一目录中留存上版备份，接手失败时尝试还原。更换安装位置或手动处理拦截后，可点「检查更新」重试。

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

发布账号在 Windows 安装 Python 的 cryptography 和 pywin32 后可执行 `python sign-release.py`，用当前用户的受保护本地密钥签署两个安装包。请在构建前更新 desktop/update.go 的版本、前端版本以及 package-mac.py 的版本和构建号。运行 build.ps1、签名，再设置 VC_CHECK_RELEASE=yes 并在 desktop 运行 `go test -run TestReleasePackages .`。把两个 ZIP 与 release/latest.json 在同一提交推送到 main。原版签名密钥不在仓库内，请维护者妥善保留原发布账号和密钥。独立维护的分支需使用自己的更新地址及发布公钥，`python sign-release.py --init` 可在首次配置时生成本机签名密钥，已有密钥时只显示公钥。

界面使用 [Ant Design X](https://github.com/ant-design/x)、[React](https://github.com/facebook/react) 和 [Lucide](https://github.com/lucide-icons/lucide)。桌面集成使用 [purego](https://github.com/ebitengine/purego) 与 [go-webview2](https://github.com/wailsapp/go-webview2)。
