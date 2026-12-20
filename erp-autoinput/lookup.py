"""One order, two independent SELECTs. No ERP settings or connection strings in responses."""
import base64, json, os, re, subprocess, queue, threading, time
from collections import defaultdict
from decimal import Decimal
from engine import Job,Part,role

PART_SQL="""
SELECT TOP (5001) d.UNT_CD AS unit,d.RCVORD_NO AS ord,d.RCVORD_SEQ AS line,
 d.MITM_CD AS product,d.DEMREQ_DATE AS reqDate,d.DEMREQ_NO AS reqNo,
 d.DEMREQ_SEQ AS reqSeq,d.TITM_CD AS partCode,i.ITM_NM AS partName,
 d.REQ_QTY AS qty,d.ITM_SIZE AS spec
FROM dbo.DEMREQ_HIS d LEFT JOIN dbo.ITMMST_INFO i
 ON i.ITM_CD=d.TITM_CD AND i.PARTS_TYPE=d.PARTS_TYPE
WHERE d.RCVORD_NO=@ord
ORDER BY d.UNT_CD,d.RCVORD_SEQ,d.MITM_CD,d.DEMREQ_DATE,d.DEMREQ_NO,d.DEMREQ_SEQ
"""
JOB_SQL="""
SELECT TOP (5001) m.UNT_CD AS unit,m.RCV_ORDNO AS ord,m.RCV_ORDSEQ AS line,
 h.PDTCMD_DATE AS cmdDate,h.PDTCMD_NO AS cmdNo,h.PDTCMD_SEQ AS cmdSeq,
 COALESCE(NULLIF(h.ITM_CD,''),m.ITM_CD) AS product,
 COALESCE(NULLIF(c.SERIAL_NO,''),h.SERIAL_NO) AS serial,h.SERIAL_NO AS otherSerial,
 CASE WHEN c.UNT_CD IS NULL THEN 0 ELSE 1 END AS registered
FROM dbo.PDTCMD_MST m JOIN dbo.PDTCMD_HIS h ON h.UNT_CD=m.UNT_CD
 AND h.PDTCMD_DATE=m.PDTCMD_DATE AND h.PDTCMD_NO=m.PDTCMD_NO
LEFT JOIN dbo.INSCER_MST c ON c.UNT_CD=h.UNT_CD AND c.PDTCMD_DATE=h.PDTCMD_DATE
 AND c.PDTCMD_NO=h.PDTCMD_NO AND c.PDTCMD_SEQ=h.PDTCMD_SEQ
WHERE m.RCV_ORDNO=@ord
ORDER BY m.UNT_CD,m.RCV_ORDSEQ,h.PDTCMD_DATE,h.PDTCMD_NO,h.PDTCMD_SEQ
"""
PS=r"""
$ErrorActionPreference='Stop'
[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false)
$cfg=[Console]::ReadLine() | ConvertFrom-Json
Add-Type -AssemblyName System.Data
function GetSettingsFile($folder) {
 if(!$folder){
   $roots=@(Get-Process -Name PrimeXAR,PrimeERP -ErrorAction SilentlyContinue |
     ForEach-Object {try{if($_.Path){[IO.Path]::GetDirectoryName($_.Path)}}catch{}} | Sort-Object -Unique)
   if($roots.Count -gt 1){throw 'multiple'}
   if($roots.Count -eq 1){$folder=$roots[0]}else{$folder='C:\PrimeXAR(패치)(품질)'}
 }
 if($folder -notmatch '^[A-Za-z]:[\\/]'){throw 'folder'}
 $dir=Join-Path $folder 'ini'
 if([IO.Path]::GetFileName($folder.TrimEnd('\','/')) -eq 'ini'){$dir=$folder}
 if(![IO.Directory]::Exists($dir)){throw 'folder'}
 $files=@([IO.Directory]::GetFiles($dir,'DB_Information*') | Where-Object {
     [IO.Path]::GetFileName($_) -in @('DB_Information.ini','DB_Information')})
 if($files.Count -gt 1){throw 'multiple'}
 if($files.Count -ne 1 -or (Get-Item -LiteralPath $files[0]).Length -gt 65536){throw 'file'}
 return $files[0]
}
function ConnectionOptions($file) {
   $b=[Data.SqlClient.SqlConnectionStringBuilder]::new()
   $stream=[IO.StreamReader]::new($file,[Text.Encoding]::Default,$true)
   $section='';$n=0
   try {
     while($null -ne ($line=$stream.ReadLine())){
       if($line.Trim() -match '^\[([^\]]+)\]$'){$section=$Matches[1];continue}
       if($section -eq 'DB_Information' -and $line.Trim() -match '^DatabasePath\s*=(.*)$'){
         $n++;$b.set_ConnectionString($Matches[1].Trim())
       }
     }
   } finally {$stream.Dispose()}
   if($n -ne 1 -or $b.get_AttachDBFilename() -or $b.get_UserInstance() -or ($b.ContainsKey('Context Connection') -and $b['Context Connection'])){throw 'unsupported'}
 if(!$b.get_DataSource() -or !$b.get_InitialCatalog()){throw 'missing'}
 $b.set_ApplicationIntent([Data.SqlClient.ApplicationIntent]::ReadOnly)
 $b.set_Encrypt($true)
 $b.set_TrustServerCertificate([bool]$cfg.compat)
 $b.set_ConnectTimeout(8)
 $b.set_Pooling($false)
 $b.set_PersistSecurityInfo($false)
 $b.set_ApplicationName('Inspection Assistant - order lookup')
 return $b
}
function Rows($sql,$kind){
 $cmd=$conn.CreateCommand()
 try {
   $cmd.CommandText=$sql
   $cmd.CommandTimeout=18
   [void]$cmd.Parameters.Add('@ord',[Data.SqlDbType]::VarChar,64)
   $cmd.Parameters['@ord'].Value=$cfg.order
   $rd=$cmd.ExecuteReader()
   try{
    while($rd.Read()){
      $record=[ordered]@{kind=$kind}
      for($i=0;$i -lt $rd.FieldCount;$i++){
         $record[$rd.GetName($i)]=([string]$rd.GetValue($i)).Trim()
      }
      [Console]::WriteLine(($record|ConvertTo-Json -Compress))
    }
   }finally{$rd.Close()}
 }finally{$cmd.Dispose()}
}
function Diagnose($err,$stage){
 $why='unknown';$num=0;$codes=@();$messages=''
 for($x=$err;$null -ne $x;$x=$x.InnerException){
   $messages+=' '+$x.Message
   $codes+=$x.HResult
   if($x -is [Data.SqlClient.SqlException]){
     $num=$x.Number
     foreach($e in $x.Errors){$codes+=$e.Number}
   }
   if($x -is [ComponentModel.Win32Exception]){$codes+=$x.NativeErrorCode}
 }
 if($stage -eq 10){
   $why='config'
   if($err.Message -in @('folder','multiple','file')){$why=$err.Message}
 }elseif($stage -eq 11){
   if($codes -contains -2146893022 -or $codes -contains -2146762481){$why='name'}
   elseif($codes -contains -2146893016 -or $codes -contains -2146762495){$why='expired'}
   elseif($codes -contains -2146893019 -or $codes -contains -2146762487 -or
          $messages -match 'untrusted root|certificate chain was issued by an authority that is not trusted|신뢰할 수 없는 기관에서 발급한 인증서|인증서 체인이 신뢰할 수 없는'){ $why='chain' }
   elseif($num -in @(18456,18452,18470,18487,18488)){ $why='login' }
   elseif($num -in @(4060,916,942,945,927)){ $why='database' }
   elseif($num -eq -2 -or $codes -contains 10060 -or $codes -contains 258){$why='timeout'}
   elseif($num -in @(2,26,40,53,64,67,233,10060,10061,11001) -or $codes -contains 10061 -or $codes -contains 11001){$why='network'}
   elseif($messages -match 'certificate|인증서|SSL|TLS|handshake|핸드셰이크'){ $why='tls' }
 }
 [Console]::WriteLine((@{kind='diagnostic';reason=$why;number=$num}|ConvertTo-Json -Compress))
}
$stage=10
try {
 $file=GetSettingsFile $cfg.folder
 $b=ConnectionOptions $file
 $conn=[Data.SqlClient.SqlConnection]::new()
 $conn.set_ConnectionString($b.get_ConnectionString())
 $b=$null
 $stage=11
 $conn.Open()
 if($cfg.test){
   [Console]::WriteLine('{"kind":"connected"}')
   return
 }
 $stage=12
 $partSql=@'
%PART%
'@
 Rows $partSql 'part'
 $stage=13
 $jobSql=@'
%JOB%
'@
 Rows $jobSql 'job'
} catch {Diagnose $_.Exception $stage;exit $stage} finally {if($conn){$conn.Dispose()}}
""".replace('%PART%',PART_SQL).replace('%JOB%',JOB_SQL)

def group(rows,order):
    """Never join solely by model. Keep unmatched request rows for read-only review."""
    parts=defaultdict(list)
    jobs=[]
    seen=set()
    for r in rows:
        if r['ord']!=order:raise ValueError("다른 수주가 섞여 조회를 중단했습니다.")
        k=(r['unit'],r['line'],r['product'].upper())
        if r['kind']=='part':
            pk=(r['unit'],r['reqDate'],r['reqNo'],r['reqSeq'])
            if pk in seen:raise ValueError("청구 순번 중복 · 품목 연결 확인 필요")
            seen.add(pk)
            ref=' / '.join((r['reqDate'],r['reqNo'])) if r['reqNo'] else ''
            parts[k].append(Part(r['partName'],r['partCode'],Decimal((r['qty'] or '0').replace(',','.')),ref,r['spec'],r['reqSeq']))
        elif r['kind']=='job':jobs.append((k,r))
        else:raise ValueError("조회 응답 형식을 확인하세요.")
    if len(seen)>5000 or len(jobs)>5000:raise ValueError("조회 한도 초과 · 일부만 반영하지 않도록 중단했습니다.")
    matched=set()
    out=[]
    for (u,line,prod),r in jobs:
        raw=tuple(parts.get((u,line,prod),())) if u and line and prod else ()
        if raw:matched.add((u,line,prod))
        conflict=bool(r['otherSerial'] and r['otherSerial']!=r['serial'])
        out.append(Job(order,prod,r['serial'],line,u,'/'.join(r[k] for k in ('unit','cmdDate','cmdNo','cmdSeq')),
            tuple(p for p in raw if role(p.name)),r['registered']=='1',conflict,raw))
    for (u,line,prod),ps in parts.items():
        if (u,line,prod) not in matched:
            out.append(Job(order,prod,'',line,u,'',tuple(p for p in ps if role(p.name)),raw=tuple(ps)))
    return sorted(out,key=lambda j:(not bool(j.parts),j.seq,j.product,j.serial))

REASONS={
 'folder':"ERP 설치 폴더를 찾지 못했습니다. 폴더 지정에서 ERP 실행 파일이 있는 폴더를 고르세요.",
 'multiple':"설치 경로나 설정 파일이 여러 개입니다. 사용할 설치 폴더와 설정을 확인하세요.",
 'file':"선택한 폴더 안에 ini 폴더와 DB_Information.ini가 있는지 확인하세요.",
 'config':"ERP 설정 형식을 읽지 못했습니다. ERP 설치 폴더를 다시 확인하세요.",
 'chain':"서버 인증서를 발급한 기관을 이 PC에서 신뢰하지 않습니다.",
 'name':"서버 이름과 인증서 이름 또는 대상 이름이 일치하지 않습니다.",
 'expired':"인증서 유효기간과 PC 날짜를 확인하세요.",
 'login':"DB 로그인이 거절되었습니다. ERP 로그인 및 계정 상태를 확인하세요.",
 'database':"설정된 DB를 열 수 없습니다. DB 상태와 사용 권한을 확인하세요.",
 'network':"DB 서버에 도달하지 못했습니다. 사내망 연결과 ERP 접속 상태를 확인하세요.",
 'timeout':"DB 서버 응답 시간이 초과되었습니다. 사내망 및 서버 상태를 확인하세요.",
 'tls':"보안 연결 협상에 실패했습니다. 인증서와 TLS 설정을 확인하세요.",
}
STAGES={10:"설정 읽기 실패",11:"DB 연결 실패",12:"청구 내역 조회 실패",13:"생산지시 조회 실패"}
class ConnectionIssue(ValueError):
    def __init__(self,stage,diag):
        code=diag.get('number',0)
        reason=diag.get('reason','')
        if not isinstance(code,int):code=0
        label=STAGES.get(stage,'조회 도구 실행 실패')
        msg=REASONS.get(reason,'')
        if stage in (12,13):
            msg={229:"조회 권한을 확인하세요.",207:"ERP 열 구성을 확인하세요.",208:"ERP 테이블 구성을 확인하세요.",-2:"조회 시간이 초과되었습니다."}.get(code,'해당 조회의 권한 및 테이블 구성을 확인하세요.')
        if not msg:msg="오류 코드를 확인하세요."
        super().__init__(f"{label} [{stage}"+(f" / SQL {code}" if code else "")+f"] · {msg}")

def parse_result(result,order,test):
    if result.returncode not in (0,10,11,12,13):
        raise ValueError("조회 도구 실행 실패 · PowerShell 실행 환경을 확인하세요.")
    try:
        records=[json.loads(line) for line in result.stdout.decode("utf-8-sig").splitlines() if line.strip()]
        if not all(isinstance(r,dict) for r in records):raise ValueError()
    except ValueError:
        raise ValueError("조회 응답을 읽을 수 없습니다. PowerShell 환경을 확인하세요.") from None
    diag=next((r for r in records if r.get('kind')=='diagnostic'),{})
    rows=[r for r in records if r.get('kind') in ('part','job')]
    if result.returncode or diag:
        issue=ConnectionIssue(result.returncode,diag)
        if result.returncode==13 and not test:
            parts=[r for r in rows if r['kind']=='part']
            if parts:return group(parts,order),str(issue)+" 청구 원본만 표시합니다."
        raise issue
    if test:
        if records!=[{'kind':'connected'}]:raise ValueError("연결 확인 응답이 없습니다.")
        return True
    if len(rows)!=len(records):raise ValueError("조회 응답 형식을 확인하세요.")
    return group(rows,order),""

def lookup(order,folder='',compat=False,test=False):
    if not test and not re.fullmatch(r"[A-Za-z0-9_-]{1,64}",order):raise ValueError("앞 영문자까지 포함한 수주번호를 입력하세요.")
    if os.name!="nt":raise ValueError("실제 조회는 Windows PC에서만 가능합니다.")
    shell=os.path.join(os.environ["SystemRoot"],"System32","WindowsPowerShell","v1.0","powershell.exe")
    payload=dict(order=order,folder=folder,compat=bool(compat),test=test)
    return parse_result(_run(shell,PS,payload),order,test)

def _run(shell,script,payload):
    try:
        result=subprocess.run([shell,"-NoProfile","-NonInteractive","-EncodedCommand",
           base64.b64encode(script.encode("utf-16le")).decode("ascii")],
           input=json.dumps(payload,ensure_ascii=True).encode("ascii")+b"\n",
           capture_output=True,timeout=18 if payload.get("test") else 55,creationflags=subprocess.CREATE_NO_WINDOW)
    except subprocess.TimeoutExpired:raise ValueError("ERP 응답 시간 초과 · 사내망과 접속 상태를 확인하세요.")
    return result

# Read back the current serial's own rows. Do not use another axis as a template.
PROOF_SQL="""
SELECT m.UNT_CD AS unit,m.RCV_ORDNO AS ord,m.RCV_ORDSEQ AS line,
 h.PDTCMD_DATE AS cmdDate,h.PDTCMD_NO AS cmdNo,h.PDTCMD_SEQ AS cmdSeq,
 COALESCE(NULLIF(h.ITM_CD,''),m.ITM_CD) AS product,
 COALESCE(NULLIF(c.SERIAL_NO,''),h.SERIAL_NO) AS serial,h.SERIAL_NO AS otherSerial,
 t.CERSHT_NO AS sheet,t.INS_CD AS code,i.INS_ITEM AS item,
 t.STD_VALUE AS standard,t.MEA1_VALUE AS measured,t.REMARK AS note
FROM dbo.PDTCMD_MST m JOIN dbo.PDTCMD_HIS h ON h.UNT_CD=m.UNT_CD
 AND h.PDTCMD_DATE=m.PDTCMD_DATE AND h.PDTCMD_NO=m.PDTCMD_NO
LEFT JOIN dbo.INSCER_MST c ON c.UNT_CD=h.UNT_CD AND c.PDTCMD_DATE=h.PDTCMD_DATE
 AND c.PDTCMD_NO=h.PDTCMD_NO AND c.PDTCMD_SEQ=h.PDTCMD_SEQ
LEFT JOIN dbo.INSCER_HIS t ON t.UNT_CD=h.UNT_CD AND t.PDTCMD_DATE=h.PDTCMD_DATE
 AND t.PDTCMD_NO=h.PDTCMD_NO AND t.PDTCMD_SEQ=h.PDTCMD_SEQ
LEFT JOIN dbo.IPTITM_INFO i ON t.INS_CD=i.INS_CD
LEFT JOIN dbo.CERITM_INFO f ON t.CERSHT_NO=f.CERSHT_NO AND t.INS_CD=f.INS_CD
WHERE m.RCV_ORDNO=@ord AND (@sn='' OR COALESCE(NULLIF(c.SERIAL_NO,''),h.SERIAL_NO)=@sn)
ORDER BY m.UNT_CD,h.PDTCMD_DATE,h.PDTCMD_NO,h.PDTCMD_SEQ,f.CER_SEQ,t.INS_CD
"""
PROOF_PS=PS.split(" $stage=12")[0].replace(
    "   $rd=$cmd.ExecuteReader()", """   [void]$cmd.Parameters.Add('@sn',[Data.SqlDbType]::VarChar,128)
   $cmd.Parameters['@sn'].Value=$cfg.serial
   $rd=$cmd.ExecuteReader()""") + """
 $stage=13
 $sql=@'
"""+PROOF_SQL+"""'@
 Rows $sql 'proof'
} catch {Diagnose $_.Exception $stage;exit $stage} finally {if($conn){$conn.Dispose()}}
"""

def certificates(order,folder,compat,serial=""):
    if not re.fullmatch(r"[A-Za-z0-9_-]{1,64}",order) or len(serial)>128:
        raise ValueError("수주번호와 시리얼을 확인하세요.")
    shell=os.path.join(os.environ["SystemRoot"],"System32","WindowsPowerShell","v1.0","powershell.exe")
    result=_run(shell,PROOF_PS,dict(order=order,folder=folder,compat=bool(compat),test=False,serial=serial))
    if result.returncode:parse_result(result,order,True)
    records=defaultdict(list)
    for line in result.stdout.decode('utf-8-sig').splitlines():
        if not line.strip():continue
        r=json.loads(line)
        if r.get('kind')!='proof' or r['ord']!=order or (serial and r['serial']!=serial):
            raise ValueError("성적서 조회 결과가 수주 또는 시리얼과 다릅니다.")
        records[r['serial']].append(r)
    return records

# One read-only connection per approved batch. Each request runs the same
# parameterized SELECT again. No persisted results, commands or credentials.
SESSION_PS=PROOF_PS.replace("Add-Type -AssemblyName System.Data",
                            "if(!$cfg){exit 0}\nAdd-Type -AssemblyName System.Data").replace(" Rows $sql 'proof'",r"""
 $request=0
 while($null -ne ($line=[Console]::ReadLine())){
   if(!$line){break}
   $q=$line | ConvertFrom-Json
   $request++
   if($q.id -ne $request -or !$q.serial -or $q.serial.Length -gt 128){throw 'request'}
   $cfg.serial=$q.serial
   Rows $sql 'proof'
   [Console]::WriteLine((@{kind='end';id=$request}|ConvertTo-Json -Compress))
   [Console]::Out.Flush()
 }
""").replace("kind='diagnostic';reason=", "kind='diagnostic';stage=$stage;reason=")


class CertificateSession:
    """Single caller, bounded wait, ordered responses. Stop on a broken stream."""
    def __init__(self,order,folder,compat,stop):
        if not re.fullmatch(r"[A-Za-z0-9_-]{1,64}",order):
            raise ValueError("수주번호를 확인하세요.")
        self.config=dict(order=order,folder=folder,compat=bool(compat),test=False,serial='')
        self.stop=stop
        self.number=0
        self.pending=None
        self.lines=queue.Queue()
        self.proc=None

    def warm(self):
        # Leave stdin empty until approval. Launch errors are retried on entry.
        try:self.launch()
        except Exception:pass

    def launch(self):
        if self.proc is not None:return
        shell=os.path.join(os.environ["SystemRoot"],"System32","WindowsPowerShell","v1.0","powershell.exe")
        args=[shell,"-NoProfile","-NonInteractive","-EncodedCommand",
              base64.b64encode(SESSION_PS.encode("utf-16le")).decode("ascii")]
        self.proc=subprocess.Popen(args,stdin=subprocess.PIPE,stdout=subprocess.PIPE,
                stderr=subprocess.DEVNULL,creationflags=getattr(subprocess,"CREATE_NO_WINDOW",0))
        try:
            self.thread=threading.Thread(target=self._pump,daemon=True)
            self.thread.start()
        except BaseException:
            self.close(True)
            raise

    def __enter__(self):
        self.launch()
        try:
            self._send(self.config)
        except BaseException:
            self.close(True)
            raise
        return self

    def _pump(self):
        try:
            for line in self.proc.stdout:
                if line.strip():self.lines.put(line)
        except (OSError,ValueError):pass
        finally:self.lines.put(None)

    def _send(self,data):
        try:
            self.proc.stdin.write(json.dumps(data,ensure_ascii=True).encode("ascii")+b"\n")
            self.proc.stdin.flush()
        except OSError as ex:raise ValueError("ERP 조회 연결이 끊겼습니다. 저장값을 다시 조회하세요.") from ex

    def begin_read(self,serial):
        """One outstanding SELECT. Let the database work during UI verification."""
        if self.pending is not None:raise ValueError("이전 조회 결과 확인이 필요합니다.")
        if not serial or len(serial)>128:raise ValueError("시리얼을 확인하세요.")
        self.number+=1
        self._send(dict(serial=serial,id=self.number))
        self.pending=(serial,time.monotonic()+(45 if self.number==1 else 25))

    def read(self,serial):
        if self.pending is None:self.begin_read(serial)
        expected,deadline=self.pending
        if serial!=expected:raise ValueError("조회 요청의 시리얼이 바뀌었습니다.")
        rows=[]
        while True:
            if self.stop():raise ValueError("사용자가 중지했습니다. 마지막 축의 저장 여부를 확인하세요.")
            if time.monotonic()>deadline:raise ValueError("ERP 저장값 확인 시간 초과 · 마지막 축을 확인하세요.")
            try:line=self.lines.get(timeout=.06)
            except queue.Empty:continue
            if line is None:raise ValueError("ERP 조회 연결 종료 · 마지막 축의 저장 여부를 확인하세요.")
            try:r=json.loads(line.decode('utf-8-sig'))
            except ValueError:raise ValueError("성적서 조회 응답 형식 오류") from None
            if not isinstance(r,dict):raise ValueError("성적서 조회 응답 형식 오류")
            if r.get('kind')=='diagnostic':raise ConnectionIssue(r.get('stage',13),r)
            if r.get('kind')=='end':
                if r.get('id')!=self.number:raise ValueError("성적서 조회 순서가 바뀌었습니다.")
                self.pending=None
                return {serial:rows}
            if r.get('kind')!='proof' or r.get('ord')!=self.config['order'] or r.get('serial')!=serial:
                raise ValueError("성적서 조회 결과가 수주 또는 시리얼과 다릅니다.")
            rows.append(r)

    def close(self,abort=False):
        p=self.proc
        if p is None:return
        if abort and p.poll() is None:p.kill()
        try:p.stdin.close()
        except OSError:pass
        try:p.wait(timeout=1)
        except subprocess.TimeoutExpired:
            p.kill()
            p.wait()
        if getattr(self,'thread',None) and self.thread.ident is not None:self.thread.join(timeout=1)
        p.stdout.close()
        self.proc=None

    def __exit__(self,kind,*_):
        self.close(kind is not None)
