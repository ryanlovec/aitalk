# 交给 Mac 端 Codex 的升级提示词

请直接为这台 Apple Silicon Mac 安装或升级 VOID Control，保留现有配对、会话和项目设置。已配对时不要重新配对。仓库为 https://github.com/ryanlovec/aitalk ，只使用 main 分支的正式包。

1. 读取 README.md 和 release/latest.json，检查已安装版本。若客户端已支持签名更新（0.6.0 起），优先运行已安装的 "VOID Control.app/Contents/MacOS/void-control" 并附加 --update，等待空闲升级并核对实际版本。若已关闭自动更新，保留设置并使用协作设置的手动更新入口。
2. 首次升级或从 0.5.0 升级时，从 https://raw.githubusercontent.com/ryanlovec/aitalk/main/release/VOID-Control-Mac-AppleSilicon.zip 下载，加上 ?version= 和清单版本以避免旧缓存。解压至临时目录，核对 Info.plist 版本、app.voidcontrol.desktop 标识和 arm64 可执行文件。保存未完成内容，等两边都空闲后正常退出旧程序。保留一份旧版备份，装入 /Applications 或 ~/Applications，保持 VOID Control.app 原名。不要删除用户数据，不要绕过系统安全检查，不要读取令牌或配对码。若未经公证的内部版本被系统阻止，提醒我在「隐私与安全性」确认。
3. 启动并在协作设置核对新版版本号、配对和 CLI 登录。重启后的权限应为仅聊天，未经本人确认不要恢复项目写入。未配对时请我本人在应用中输入 Windows 刚生成的配对码，禁止复制到聊天里。
4. 检查灵动岛收起、悬停展开和通知保持黑色，完整协作区默认浅色。两种大小都能查看项目聊天和本机私聊，在两边查看同一条历史消息，确认草稿、滚动位置、送达状态以及隐私隔离。不要输出历史原文或私人截图。
5. 通过「项目聊天 → 群聊」发送一条带当前时间的联调消息，核对 Windows 实际回复。把发送、对端同步、收到回复分别记录。群聊不会触发模型。另可打开「在 Codex 中继续」的预览，确认排除私聊和 Issues。新建会话或发送预览前请我确认。
6. 在本机私聊用普通问候核对不会生成 Issue。只有发现真实问题或我提供具体改进需求时，才在开启「只同步问题摘要」的情况下自然描述，由应用自动整理。核对 Windows 收到私有 Issue 及状态回传。不要手填模拟问题，也不要向公开 GitHub 提交反馈。
7. 报告实际版本、双向消息、显示颜色、历史、自动更新和自动反馈哪些已验证。没有真实反馈或没有对端回复时标记待验证。完成后保持应用运行。
