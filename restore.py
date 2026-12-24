"""Rebuild the original Windows programs without starting them or connecting to ERP."""
from pathlib import Path
import hashlib, json, os, subprocess, sys, urllib.request, zipfile

ROOT = Path(__file__).resolve().parent
REFS = ROOT / '.refs'
PACKAGES = {
    'microsoft.netframework.referenceassemblies.net48': ('1.0.3', '8a7e348538e7eb91351696911689f49e3d4f63f8bab517432bbe159b8b1104a2'),
    'microsoft.windows.sdk.contracts': ('10.0.19041.1', '7dc674587605f02b0b22266071834dd6e23efaeed0d615c2a7f1c2601c18698d'),
    'system.runtime.windowsruntime': ('4.7.0', 'e36bc23b21d5c14372706d3098f0bf5e383f7f98d1b36f02eab31184c37eb8ec'),
}

def verify(path, expected):
    if hashlib.sha256(path.read_bytes()).hexdigest() != expected:
        raise ValueError('SHA-256 mismatch: ' + str(path))

def restore_refs():
    REFS.mkdir(exist_ok=True)
    for name, (version, digest) in PACKAGES.items():
        archive = REFS / (name + '.nupkg')
        if not archive.exists():
            url = f'https://api.nuget.org/v3-flatcontainer/{name}/{version}/{name}.{version}.nupkg'
            with urllib.request.urlopen(url, timeout=90) as response:
                data = response.read()
            if hashlib.sha256(data).hexdigest() != digest:
                raise ValueError('Invalid package: ' + name)
            archive.write_bytes(data)
        verify(archive, digest)
        with zipfile.ZipFile(archive) as z:
            z.extractall(REFS / name)

def build(app):
    folder = ROOT / app['name']
    if app['name'] == 'erp-autoinput':
        exe = folder / 'ERP_AutoInput.exe'
        env = dict(os.environ, GOOS='windows', GOARCH='amd64', GOENV='off',
                   GOTOOLCHAIN='local', CGO_ENABLED='0')
        subprocess.run(['go','build','-trimpath','-buildvcs=false','-ldflags=-s -w -H=windowsgui',
                        '-o',str(exe),'launcher_windows.go','updater.go'],env=env,cwd=folder,check=True)
        archive = folder / f"ERP_AutoInput_{app['version']}.pyz"
        with zipfile.ZipFile(archive,'w') as z:
            for n in (folder / 'pyz-files.txt').read_text().splitlines():
                z.writestr(zipfile.ZipInfo(n),(folder / n).read_bytes(),compress_type=zipfile.ZIP_DEFLATED,compresslevel=9)
        verify(archive,app['pyz_sha256'])
    else:
        exe = folder / app['exe']
        subprocess.run(['pwsh','-NoProfile','-File','Build.ps1'],cwd=folder,check=True)
    verify(exe, app['exe_sha256'])
    print('PASS', app['name'], app['version'], flush=True)

if __name__ == '__main__':
    entries = json.loads((ROOT / 'releases.json').read_text(encoding='utf-8'))
    requested = set(sys.argv[1:])
    if requested - {a['name'] for a in entries}:
        raise SystemExit('Unknown application')
    entries = [a for a in entries if not requested or a['name'] in requested]
    if any(a['name'] != 'erp-autoinput' for a in entries):
        restore_refs()
    for entry in entries:
        build(entry)
