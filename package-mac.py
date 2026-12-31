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
info=dict(CFBundleIdentifier='app.voidcontrol.desktop',CFBundleName='VOID Control',CFBundleDisplayName='VOID Control',CFBundleExecutable='void-control',CFBundlePackageType='APPL',CFBundleVersion='7',CFBundleShortVersionString='0.6.0',LSUIElement=True,NSAppTransportSecurity={'NSAllowsLocalNetworking':True},LSMinimumSystemVersion='12.0',NSHighResolutionCapable=True)
def pack(z,path,data,perm=0o644):
    entry=ZipInfo(path,time.localtime()[:6]);entry.create_system=3;entry.external_attr=(stat.S_IFREG|perm)<<16
    z.writestr(entry,data,compress_type=ZIP_DEFLATED)
dest=folder/'VOID-Control-Mac-AppleSilicon.zip'
exe='VOID Control.app/Contents/MacOS/void-control'
with ZipFile(dest,'w') as z:
    pack(z,exe,binary,0o755)
    pack(z,'Third Party Notices.txt',(folder.parent/'THIRD_PARTY_NOTICES.txt').read_bytes())
    pack(z,'VOID Control.app/Contents/Info.plist',plistlib.dumps(info))
    pack(z,'先读我.txt','''VOID Control 0.6.0 · Apple Silicon

1. 如果有旧版本在运行，先点左下角电源键退出。将 VOID Control.app 拖入应用程序并打开。当前内部版本未经过 Apple 公证，若系统拦截请先核实来源，并由用户在「隐私与安全性」确认。
2. 屏幕顶部黑色灵动岛，悬停展开，移开自动收回。悬停展开仍是黑色，进入「协作区」后默认为浅色。小窗和大窗都有「项目聊天」和「本机私聊」。需要已用 ChatGPT 登录的 Codex CLI。发送后可点「在 Codex 中继续」。同一时间请只从一个窗口发言。
3. 在 Windows 生成一次性配对码，通过私密渠道传到 Mac。点灵动岛的「连接另一台设备」输入。码 15 分钟有效，包含站点访问凭据，请勿给 AI、贴到聊天记录或写入仓库。
4. 普通私聊不进入协作群。配对后由本机 Codex 整理反馈，只同步问题摘要。可点输入框下方开关关闭。两端可在 Issues 查看反馈和改变状态，到「协作设置」切换提示音和外观。
5. 点击右上角「协作区」进入平级协作。普通群聊不调用模型。点击项目聊天的「在 Codex 中继续」，预览并确认后，可按本机项目目录续聊。两台电脑各自配置「协作设置」。先开启只读，在两台机器间验证后再决定是否启用项目写入。收到的新任务会按本机权限自动执行。
6. 应用启动后和每隔 10 分钟检查 GitHub。已验证的新版会在没有草稿、任务和待发消息时，收起灵动岛 30 秒后安装。升级后保留配对，协作权限恢复仅聊天。协作设置可暂停或手动检查。系统拦截时请确认来源并按系统提示操作。
7. 关窗或收回灵动岛不退出程序。完整退出请点协作面板左下角的电源键。不要在私聊或群里填写密钥和密码。'''.encode('utf-8'))
with ZipFile(dest) as z:
    assert z.testzip() is None and (z.getinfo(exe).external_attr>>16) & 0o111
    print('Apple Silicon arm64, ad hoc load command, ZIP executable, bytes',dest.stat().st_size)
