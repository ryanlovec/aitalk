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
info=dict(CFBundleIdentifier='app.voidcontrol.desktop',CFBundleName='VOID Control',CFBundleDisplayName='VOID Control',CFBundleExecutable='void-control',CFBundlePackageType='APPL',CFBundleVersion='3',CFBundleShortVersionString='0.2.0',LSUIElement=True,LSMinimumSystemVersion='12.0',NSHighResolutionCapable=True)
def pack(z,path,data,perm=0o644):
    entry=ZipInfo(path,time.localtime()[:6]);entry.create_system=3;entry.external_attr=(stat.S_IFREG|perm)<<16
    z.writestr(entry,data,compress_type=ZIP_DEFLATED)
dest=folder/'VOID-Control-Mac-AppleSilicon.zip'
exe='VOID Control.app/Contents/MacOS/void-control'
with ZipFile(dest,'w') as z:
    pack(z,exe,binary,0o755)
    pack(z,'VOID Control.app/Contents/Info.plist',plistlib.dumps(info))
    pack(z,'先读我.txt','''VOID Control 0.2.0 · Apple Silicon 开发端

1. 将 VOID Control.app 拖入应用程序，双击打开。此内部版本未经过 Apple 公证。如果系统阻止，请先确认文件来自自己的 Windows 指挥端，再在系统设置的隐私与安全性中查看打开选项。
2. 点击输入配对码。在 Windows 版点击生成配对码并私下传到 Mac 粘贴。不要把它发到群里。
3. 测试群聊。普通消息不消耗 Codex 额度。
4. 在 Mac 本机完成 Codex CLI 的 ChatGPT 登录。接单设置中选择项目文件夹并开启只读或开发。先使用默认测试目录。只允许可信设备配对。
5. Windows 选择派给 Mac 后发送任务。开启接单前的任务需要手动接收。若要自动分配，再启用 Windows 端只读指挥并选择总指挥。
6. 关闭网页后本机程序仍运行。再次打开应用可回到原窗口，也可访问 http://127.0.0.1:47187/ 。要结束运行请点左下角的电源按钮。
消息与结果保存于私有中继。请勿发送密码或账号凭证。'''.encode('utf-8'))
with ZipFile(dest) as z:
    assert z.testzip() is None and (z.getinfo(exe).external_attr>>16) & 0o111
    print('Apple Silicon arm64, ad hoc load command, ZIP executable, bytes',dest.stat().st_size)
