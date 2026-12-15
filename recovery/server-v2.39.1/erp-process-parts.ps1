 $report.stage='process_parts'
 $partsSql=@'
SELECT TOP (5001) d.UNT_CD, d.RCVORD_NO, d.RCVORD_SEQ, d.MITM_CD,
 d.DEMREQ_DATE, d.DEMREQ_NO, d.DEMREQ_SEQ, d.TITM_CD, i.ITM_NM, d.ITM_SIZE, d.REQ_QTY, r.RCV_QTY
FROM dbo.DEMREQ_HIS d
LEFT JOIN dbo.ITMMST_INFO i ON i.ITM_CD=d.TITM_CD AND i.PARTS_TYPE=d.PARTS_TYPE
LEFT JOIN (
 SELECT h.UNT_CD,h.RCVORD_NO,h.RCVORD_SEQ,h.ITM_CD,MAX(h.RCV_QTY) AS RCV_QTY
 FROM dbo.RCVORD_HIS h
 WHERE h.RCVORD_NO=@Order
 GROUP BY h.UNT_CD,h.RCVORD_NO,h.RCVORD_SEQ,h.ITM_CD
 HAVING COUNT(*)=1
) r ON r.UNT_CD=d.UNT_CD AND r.RCVORD_NO=d.RCVORD_NO
 AND r.RCVORD_SEQ=d.RCVORD_SEQ AND r.ITM_CD=d.MITM_CD
WHERE d.RCVORD_NO=@Order
ORDER BY d.UNT_CD,d.RCVORD_SEQ,d.MITM_CD,d.DEMREQ_DATE,d.DEMREQ_NO,d.DEMREQ_SEQ
'@
 $cmd=$conn.CreateCommand()
 $cmd.CommandText=$partsSql
 $cmd.CommandTimeout=25
 [void]$cmd.Parameters.Add('@Order',[Data.SqlDbType]::VarChar,100)
 $cmd.Parameters['@Order'].Value=$CertificateOrder
 $rd=$cmd.ExecuteReader()
 $rows=New-Object 'Collections.Generic.List[object]'
 try{while($rd.Read()){
   if($rows.Count -ge 5000){$report.truncated=$true;break}
   $rows.Add([ordered]@{
     unit=([string]$rd[0]).Trim();order=([string]$rd[1]).Trim();line=([string]$rd[2]).Trim();robot=([string]$rd[3]).Trim()
     req_date=[string]$rd[4];req_no=([string]$rd[5]).Trim();req_seq=[string]$rd[6]
     code=([string]$rd[7]).Trim();name=([string]$rd[8]).Trim();spec=([string]$rd[9]).Trim()
     robot_qty=[Convert]::ToString($rd[11],[Globalization.CultureInfo]::InvariantCulture)
     qty=[Convert]::ToString($rd[10],[Globalization.CultureInfo]::InvariantCulture)
   })
 }}finally{$rd.Close();$cmd.Dispose()}
 $report.process_parts=@($rows.ToArray());$report.status='process_parts';$report.stage='done'
