#!/usr/bin/env python3
"""Generate public configuration and RSA-signed manifests. Keep private keys outside the repo."""
import argparse, base64, hashlib, json, pathlib, re, subprocess, tempfile, urllib.parse
ROOT=pathlib.Path(__file__).resolve().parents[1]
def https(s):
    u=urllib.parse.urlparse(s)
    if u.scheme!='https' or not u.hostname or u.username is not None or u.fragment: raise ValueError('HTTPS URL required')
    return s
def openssl(*args, data=None): return subprocess.run(['openssl',*map(str,args)], input=data, check=True, stdout=subprocess.PIPE).stdout
def b64(b): return base64.b64encode(b).decode('ascii')
def write(p,obj):
    p.parent.mkdir(parents=True,exist_ok=True);p.write_text(json.dumps(obj,ensure_ascii=False,indent=2)+'\n',encoding='utf-8')
def asset(p,url):
    size=p.stat().st_size
    if not 0<size<=512*1024*1024: raise ValueError('invalid asset size')
    h=hashlib.sha256()
    with p.open('rb') as f:
        for block in iter(lambda:f.read(1024*1024),b''): h.update(block)
    return {'url':https(url),'sha256':h.hexdigest(),'size':size}
p=argparse.ArgumentParser(); sub=p.add_subparsers(dest='cmd',required=True)
c=sub.add_parser('configure');c.add_argument('--key',required=True,type=pathlib.Path);c.add_argument('--manifest-url',required=True);c.add_argument('--auto-check',action='store_true')
s=sub.add_parser('sign');s.add_argument('--key',required=True,type=pathlib.Path);s.add_argument('--version',required=True);s.add_argument('--android-code',required=True,type=int);s.add_argument('--windows',required=True,type=pathlib.Path);s.add_argument('--android',required=True,type=pathlib.Path);s.add_argument('--windows-url',required=True);s.add_argument('--android-url',required=True);s.add_argument('--notes',default='');s.add_argument('--output',default='update.json',type=pathlib.Path)
a=p.parse_args()
if a.cmd=='configure':
    key=b64(openssl('pkey','-in',a.key,'-pubout','-outform','DER'))
    c={'manifest_url':https(a.manifest_url),'public_key':key,'auto_check':a.auto_check}
    write(ROOT/'update-config.json',c);write(ROOT/'android/app/src/main/assets/update-config.json',c)
    print('Copy update-config.json to %LOCALAPPDATA%/TVBridge/ on Windows. Rebuild Android once.')
else:
    if not re.fullmatch(r'(0|[1-9][0-9]{0,5})(\.(0|[1-9][0-9]{0,5})){2}',a.version) or not 0<a.android_code<=2100000000: raise ValueError('invalid version/code')
    m={'version':a.version,'android_version_code':a.android_code,'notes':a.notes,'windows':asset(a.windows,a.windows_url),'android':asset(a.android,a.android_url)}
    payload=json.dumps(m,ensure_ascii=False,separators=(',',':')).encode('utf-8')
    sig=openssl('dgst','-sha256','-sign',a.key,data=payload)
    write(a.output,{'payload':b64(payload),'signature':b64(sig)})
    print(a.output)
