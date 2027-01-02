from pathlib import Path
from zipfile import ZipFile,ZipInfo,ZIP_DEFLATED
import plistlib,struct,stat
import time
folder=Path(__file__).parent/'release'
binary=(folder/'checkmac').read_bytes()
magic,cpu,sub,kind,n,sz=struct.unpack_from('<6I',binary)
assert magic==0xfeedfacf and cpu==0x100000c and kind==2
p=32
for _ in range(n):
    cmd,size=struct.unpack_from('<2I',binary,p)
    if cmd==0x1d:break
    p+=size
else: raise AssertionError('missing LC_CODE_SIGNATURE')
info=dict(CFBundleIdentifier='app.voidcontrol.desktop',CFBundleName='VOID Control',CFBundleDisplayName='VOID Control',CFBundleExecutable='void-control',CFBundlePackageType='APPL',CFBundleVersion='14',CFBundleShortVersionString='0.9.1',LSUIElement=True,NSAppTransportSecurity={'NSAllowsLocalNetworking':True},LSMinimumSystemVersion='12.0',NSHighResolutionCapable=True)
def pack(z,path,data,perm=0o644):
    entry=ZipInfo(path,time.localtime()[:6]);entry.create_system=3;entry.external_attr=(stat.S_IFREG|perm)<<16
    z.writestr(entry,data,compress_type=ZIP_DEFLATED)
dest=folder/'VOID-Control-Mac-AppleSilicon.zip'
exe='VOID Control.app/Contents/MacOS/void-control'
with ZipFile(dest,'w') as z:
    pack(z,exe,binary,0o755)
    pack(z,'Third Party Notices.txt',(folder.parent/'THIRD_PARTY_NOTICES.txt').read_bytes())
    pack(z,'VOID Control.app/Contents/Info.plist',plistlib.dumps(info))
    pack(z,'先读我.txt','''VOID Control 0.9.1 · Apple Silicon

1. 如果有旧版本在运行，先点左下角电源键退出。将 VOID Control.app 拖入应用程序并打开。当前内部版本未经过 Apple 公证，若系统拦截请先核实来源，并由用户在「隐私与安全性」确认。
2. 屏幕顶部黑色灵动岛，悬停展开，移开自动收回。悬停展开仍是黑色，进入「协作区」后默认为浅色。小窗和大窗都有「项目聊天」和「本机私聊」。需要已用 ChatGPT 登录的 Codex CLI。支持识别 ChatGPT.app 内置的 Codex，安装后可在「协作设置」中点「检测」重新查找。私聊可以点「在 Codex 中继续」。中文输入法选词时窗口会降低层级并暂停收回。同一时间请只从一个窗口发言。
3. 在 Windows 生成一次性配对码，通过私密渠道传到 Mac。点灵动岛的「连接另一台设备」输入。码 15 分钟有效，包含站点访问凭据，请勿给 AI、贴到聊天记录或写入仓库。
4. 普通私聊不进入协作群。配对后由本机 Codex 整理反馈，只同步问题摘要。可点输入框下方开关关闭。两端能在项目聊天里查看反馈卡片、修改状态，点击提醒可直接定位。
5. 回车发送，Shift + 回车换行。直接发送项目消息即可调用 Windows Codex，「仅群聊」只传文字。对方版本和权限在灵动岛及协作区可见。项目聊天有消息后，点击「连接 Codex」预览并选择「创建并自动同步」。之后点击「打开 Codex」可直接进入同一条会话。自动同步按批次调用本机模型，识别问题并把卡片放在消息下面。新协作请求默认允许修改固定项目目录，旧任务不会自动重跑。可在「协作设置」改为只读或暂停。
6. 应用启动后和每隔 2 分钟检查 GitHub。已验证的新版会在没有草稿、任务和待发消息时，收起灵动岛 30 秒后安装。升级后保留配对和本机权限偏好。协作设置可暂停或手动检查。系统拦截时请确认来源并按系统提示操作。
7. 通过灵动岛的项目名称或协作区左栏在「老板看台」和「VOID Control」之间切换。在「项目管理」里检查对应 GitHub 仓库、共享重点、绑定本机源码。两台电脑使用自己的路径，旧聊天保留在灵动岛。两端都升级至 0.9.0 后再发送直播任务。
8. 关窗或收回灵动岛不退出程序。完整退出请点协作面板左下角的电源键。不要在私聊或群里填写密钥和密码。'''.encode('utf-8'))
with ZipFile(dest) as z:
    assert z.testzip() is None and (z.getinfo(exe).external_attr>>16) & 0o111
    print('Apple Silicon arm64, ad hoc load command, ZIP executable, bytes',dest.stat().st_size)
