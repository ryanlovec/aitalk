"""Create the Windows ZIP and a signed feed for the two desktop clients.

Run --init only on the publisher PC. Windows DPAPI keeps the signing key
outside this repository. A build without the publisher key cannot publish.
"""
import argparse
import base64
import json
import os
import plistlib
import re
from pathlib import Path
from zipfile import ZipFile, ZIP_DEFLATED

import win32crypt
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey

root = Path(__file__).parent.resolve()
release = root / 'release'
keyfile = Path(os.environ['APPDATA']) / 'VOID Control Publisher' / 'release-key.dat'
win = 'VOID-Control-Windows-x64.zip'
mac = 'VOID-Control-Mac-AppleSilicon.zip'


def encode(data):
    return base64.b64encode(data).decode('ascii')


def publisher(init):
    if init and not keyfile.exists():
        keyfile.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
        raw = Ed25519PrivateKey.generate().private_bytes_raw()
        sealed = win32crypt.CryptProtectData(raw, 'VOID Control Publisher', None, None, None, 1)
        with keyfile.open('xb') as out:
            out.write(sealed)
    if not keyfile.is_file():
        raise SystemExit('Use the original Windows publisher account.')
    _, key = win32crypt.CryptUnprotectData(keyfile.read_bytes(), None, None, None, 1)
    return Ed25519PrivateKey.from_private_bytes(key)


def sign(key, windows):
    version = json.loads((root/'frontend/package.json').read_text(encoding='utf-8'))['version']
    if not re.fullmatch(r'(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)', version):
        raise SystemExit('Expected a numeric release version')
    config = (root/'desktop/update.go').read_text(encoding='utf-8')
    if encode(key.public_key().public_bytes_raw()) not in config or f'const desktopVersion = "{version}"' not in config:
        raise SystemExit('Release version or publisher does not match the client')
    binary = windows.read_bytes()
    html = (root/'desktop/index.html').read_bytes()
    if not binary.startswith(b'MZ') or html not in binary:
        raise SystemExit('Rebuild Windows first')
    with ZipFile(release/mac) as bundle:
        info = plistlib.loads(bundle.read('VOID Control.app/Contents/Info.plist'))
        apple = bundle.read('VOID Control.app/Contents/MacOS/void-control')
        if info['CFBundleShortVersionString'] != version or info['CFBundleIdentifier'] != 'app.voidcontrol.desktop' or html not in apple:
            raise SystemExit('Rebuild Apple Silicon first')
    with ZipFile(release/win, 'w', compression=ZIP_DEFLATED) as bundle:
        bundle.writestr('VOID-Control.exe', binary)
        bundle.write(root/'THIRD_PARTY_NOTICES.txt', 'Third Party Notices.txt')
    data = {'version':version}
    for platform, name in (('windows', win), ('darwin', mac)):
        data[platform] = encode(key.sign(f'VOID Control package\n{version}\n{platform}\n'.encode() + (release/name).read_bytes()))
    signed = f"VOID Control update\n{version}\n{data['windows']}\n{data['darwin']}\n".encode()
    data['signature'] = encode(key.sign(signed))
    (release/'latest.json').write_text(json.dumps(data, indent=2)+'\n', encoding='utf-8')
    print('Signed both packages for', version)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--init', action='store_true')
    parser.add_argument('--windows', type=Path, default=release/'VOID-Control.exe')
    args = parser.parse_args()
    key = publisher(args.init)
    if args.init:
        print(encode(key.public_key().public_bytes_raw()))
    else:
        sign(key, args.windows)
