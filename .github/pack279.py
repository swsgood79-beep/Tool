from pathlib import Path
import json,hashlib,subprocess,os,zipfile
d=Path(os.environ["RUNNER_TEMP"])
dest=Path('../server-builds');dest.mkdir(exist_ok=True)
root='AlphaWorkComplete-Recovered'
sha=lambda data: hashlib.sha256(data).hexdigest()
binary=(d/'recovered.exe').read_bytes()
assert binary[:2]==b'MZ'
assert sha((d/'pc.zip').read_bytes())=='a9e04642907f42fa36645d031220f6c611114d632661616cc1d08f5e1d98531d'
assert sha((d/'src.zip').read_bytes())=='a8000a213abf3446a645bf8ad59e45cb46917886966552084f9d5e7f38750a1e'
src=root+'-source-PC-v1.4.279-App-v1.0.12'
windows=root+'-Windows-x64-v1.4.279.zip'
manifest='audit/build-manifest-v1.4.279.json'
notes='audit/RECOVERY-V1.4.279.md'
m={'pc_version':'1.4.279','source_commit':'d82af32cea58621a1521cc084e2d0b29b3bb9fa6','windows_gui_exe_sha256':sha(binary),'windows_gui_exe_bytes':len(binary),'apk_version':'1.0.12','apk_changed':False,'go_test_all':'pass','go_race_duel':'pass','browser_test':'Duel camera, both players, countdown, exit, roster','source_files':{str(p):sha(p.read_bytes()) for p in sorted(Path('.').glob('*.go'))}}
def save(path,data):Path(path).write_text(json.dumps(data,ensure_ascii=False,indent=2)+'\n')
save(manifest,m)
directory=d/src
with zipfile.ZipFile(d/'src.zip') as z:
 for name in z.namelist():
  path=Path(name)
  assert not path.is_absolute() and '..' not in path.parts
  f=directory/path.relative_to(src.replace('1.4.279','1.4.278'))
  f.parent.mkdir(exist_ok=True,parents=True)
  if not name.endswith('/'):f.write_bytes(z.read(name))
for file in ["duel/client.js","duel/engine.js","production.go","audit/duel-pass-279.cjs","audit/RECOVERY-V1.4.279.md",manifest]:
 (directory/file).write_bytes(Path(file).read_bytes())
checks=''.join(sha(p.read_bytes())+'  '+p.relative_to(directory).as_posix()+'\n' for p in sorted(directory.rglob('*')) if p.is_file() and p!=directory/'SHA256SUMS')
Path('SHA256SUMS').write_text(checks)
(directory/'SHA256SUMS').write_text(checks)
with zipfile.ZipFile(dest/(src+'.zip'),'w',zipfile.ZIP_DEFLATED) as z:
 for f in sorted(directory.rglob('*')):
  if f.is_file():z.write(f,f.relative_to(d))
with zipfile.ZipFile(dest/(src+'.zip')) as z:z.extractall(d/'proof')
subprocess.run(['go','build','-trimpath','-buildvcs=false','-ldflags=-s -w -H=windowsgui','-o',str(d/'rebuilt.exe'),'.'],cwd=d/'proof'/src,check=True,env={**os.environ,'GOOS':'windows','GOARCH':'amd64','CGO_ENABLED':'0'})
assert (d/'rebuilt.exe').read_bytes()==binary
with zipfile.ZipFile(d/'pc.zip') as old,zipfile.ZipFile(dest/windows,'w',zipfile.ZIP_DEFLATED) as z:
 assert root+'.exe' in old.namelist()
 for name in old.namelist():
  if name==root+'.exe':z.writestr(name,binary)
  elif name=='SHA256SUMS':z.writestr(name,sha(binary)+'  '+root+'.exe\n')
  elif name in ['RECOVERY-V1.4.278.md','build-manifest-v1.4.278.json']:continue
  else:z.writestr(name,old.read(name))
 for f in [notes,manifest]:z.write(f,Path(f).name)
for name in [windows,src+'.zip']:
 with zipfile.ZipFile(dest/name) as z:assert z.testzip() is None
 (dest/(name+'.sha256')).write_text(sha((dest/name).read_bytes())+'  '+name+'\n')
save(dest/(src+'-rebuild.json'),{'source_zip':src+'.zip','source_zip_sha256':sha((dest/(src+'.zip')).read_bytes()),'published_pc_exe_sha256':sha(binary),'rebuilt_pc_exe_sha256':sha(binary),'identical_to_existing_pc_release':True})
save(dest/'pc-update.json',{'version':'1.4.279','url':'https://raw.githubusercontent.com/swsgood79-beep/Tool/recovery-v2.39.1/recovery/server-builds/'+windows,'sha256':sha((dest/windows).read_bytes()),'exe_sha256':sha(binary),'bytes':(dest/windows).stat().st_size,'notes':'로봇 포격전에서 시간 초과 시 대전이 계속되고 상대방에게 새로 45초가 주어집니다.'})
