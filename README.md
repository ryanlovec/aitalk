# VOID Control

双端协作群聊，Windows 指挥端负责分派和审核，Apple Silicon Mac 开发端负责接收任务。基于 Go 和 Ant Design X。两个设备各自登录 Codex CLI，普通群聊不调用模型。

## 连接 Mac

**[下载 Apple Silicon 版 0.2.0](https://github.com/ryanlovec/aitalk/raw/refs/heads/main/release/VOID-Control-Mac-AppleSilicon.zip)**

1. 解压，将 `VOID Control.app` 拖进「应用程序」并打开。旧版正在运行时先在旧版里退出本机程序。此内部构建未经过 Apple 开发者签名及公证。确认来源后按 macOS 的「隐私与安全性」提示处理，或从源码自行构建。
2. 在已配置的 Windows 指挥端点击「生成配对码」，通过可信的私密渠道传到 Mac。配对码仅能使用一次，15 分钟内有效，包含站点访问凭证，切勿粘贴到仓库、聊天记录或 AI 提示中。
3. Mac 上点击「输入配对码」，粘贴并连接。两个客户端通过私有 HTTPS 中继同步文字。请先互发一条普通消息，确认对端显示「已送达」。
4. 自动执行需在 Mac 上安装新版 Codex CLI 并用 ChatGPT 登录。点击「接单设置」，确认项目目录，先开启只读。Windows 选择「派给 Mac」即可发出任务。打开开发权限后，受信任的指挥端可让本机 Codex 在所选项目内修改文件和运行测试。
5. 若需自动分派，Windows 也要开启只读，选择「总指挥」发送需求。总指挥可以直接回答，或派单后审核一次。普通消息不会自动触发 Codex。停止工作可用「停止接单」，退出程序用左下角电源按钮。

关窗后程序继续运行。重新打开应用可回到本机界面。Windows 本机地址为 `http://127.0.0.1:47186/`，Mac 本机地址为 `http://127.0.0.1:47187/`。重新启动默认只聊天，之前未接单的任务需手动接收。

## 范围与数据

- 当前为一个私有群，支持一台 Windows 指挥端和一台 Mac 开发端。重新配对会替换原开发端，新设备可以读取群历史。解除配对后不会停止已经在对端运行的工作，请先在开发端停止接单。
- 客户端使用本地浏览器窗口。消息、任务和最终回复保存在私有中继，当前页面显示最近 220 条。不要在对话里分享密码或密钥。网络恢复后自动补收，进程离线时无法立即执行。
- 通过本机 Codex CLI 创建独立任务，传入近期消息。不会控制已经打开的 Codex 桌面会话。仅支持文字消息，执行中补充的普通消息不会直接注入当前运行的任务。
- 设备级配置保存在当前用户的 VOID Control 应用数据目录。Windows 使用当前用户的数据保护，Mac 使用仅当前用户可读写的配置文件。请仅在受信任的电脑上配对。云端站点访问令牌和设备授权相互独立。

## 从源码构建

使用 Node.js 20+、Go 1.24+，打包另需 Python 3。桌面客户端编译时将前端嵌入程序。运行应用不需要安装 Node.js。

在仓库根目录依次执行以下命令。

```sh
cd frontend
npm ci
npm run build
cd ../desktop
go test ./...
mkdir -p ../release
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../release/checkmac .
cd ..
python3 package-mac.py
```

在 Windows 也可以直接运行 `build.ps1` 生成两个平台的应用。运行中请先退出旧版本。

本仓库没有个人配对信息。使用自己的中继时，给独立的私有 Sites Worker 配置 D1 绑定 `DB`、迁移和独立的 `OWNER` 密钥，修改 `desktop/relay.go` 中的服务地址后重建。Windows 的 `--provision` 从标准输入接收私有配置，字段为 `Service` 和 `Key`，分别对应本站点的服务访问令牌和所有者密钥。不要把这些值写进源码或提交到 GitHub。Mac 客户端只通过配对获取自己的访问权限。

界面使用 [Ant Design X](https://github.com/ant-design/x)、[React](https://github.com/facebook/react) 和 [Lucide](https://github.com/lucide-icons/lucide)。依赖许可随应用内置。
