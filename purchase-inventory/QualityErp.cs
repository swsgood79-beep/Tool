using System;
using System.Collections.Generic;
using System.Data;
using System.Data.SqlClient;
using System.Linq;

namespace PurchaseInventory
{
    internal sealed partial class ErpDatabase
    {
        // A receipt can include several rows of the same item on the same purchase order.
        // Match the inspection only by the complete warehouse receipt key.
        internal const string QualitySql = @"SELECT H.ITM_CD,H.PDTWHS_DATE,H.PDTWHS_NO,H.PDTWHS_SEQ,H.WHS_QTY,
 (SELECT CASE WHEN MIN(C.CST_NM)=MAX(C.CST_NM) THEN MIN(C.CST_NM) END
  FROM dbo.PDTWHS_MST M JOIN dbo.CSTMST_INFO C ON M.CST_CD=C.CST_CD
  WHERE M.UNT_CD=H.UNT_CD AND M.PDTWHS_DATE=H.PDTWHS_DATE AND M.PDTWHS_NO=H.PDTWHS_NO AND M.CST_CD<>''),
 W.DECIDE_TYPE,W.FAIL_QTY,W.INS_DATE,
 (SELECT CASE WHEN MIN(U.UNI_NM2)=MAX(U.UNI_NM2) THEN MIN(U.UNI_NM2) END
  FROM dbo.UNIMST2_INFO U WHERE U.CLASS='Q' AND U.UNI_CD2=W.FAIL_TYPE),
 W.FAIL_CONTS,W.ACT_CONTS,
 (SELECT CASE WHEN MIN(E.EMP_NM)=MAX(E.EMP_NM) THEN MIN(E.EMP_NM) END
  FROM dbo.EMPMST_INFO E WHERE E.EMP_CD=W.EMP_CD),W.FAIL_TYPE,W.EMP_CD,I.ITM_NM
FROM dbo.PDTWHS_HIS H JOIN dbo.TB_WHSINSHIS W ON H.UNT_CD=W.UNT_CD
 AND H.PDTWHS_DATE=W.PDTWHS_DATE AND H.PDTWHS_NO=W.PDTWHS_NO AND H.PDTWHS_SEQ=W.PDTWHS_SEQ
LEFT JOIN dbo.ITMMST_INFO I ON I.ITM_CD=H.ITM_CD AND I.PARTS_TYPE=H.PARTS_TYPE
WHERE H.UNT_CD=@site AND H.ITM_CD IN ({0}) AND (W.FAIL_QTY<>0 OR W.DECIDE_TYPE='1'{1})";
        // PG15S3500 reads and saves DECIDE_TYPE. INS_RESULT is the return
        // reason, WHSTYPE is permission to proceed. Neither determines stock.
        internal static string Verdict(string value)
        {
            string code=(value??"").Trim();
            switch(code){
                case "0":return "합격";
                case "1":return "불합격";
                case "":return "";
                default:return "미확인 ("+code+")";
            }
        }
        public string QualityDiagnostic {get;private set;}="";
        public List<Inspection> Inspections(CountRecord[] tracked)
        {
            var result=new List<Inspection>();
            if(tracked.Length==0)return result;
            QualityDiagnostic="";
            var codes=tracked.Select(x=>x.Item.Code).Distinct(StringComparer.OrdinalIgnoreCase).ToArray();
            for(int offset=0;offset<codes.Length;offset+=BatchSize){
                var batch=codes.Skip(offset).Take(BatchSize).ToArray();
                string[] names=batch.Select((r,i)=>"@code"+i).ToArray();
                // Re-read previously observed lines even when a pass has cleared the quantity.
                var follow=tracked.Where(x=>batch.Contains(x.Item.Code,StringComparer.OrdinalIgnoreCase)).SelectMany(x=>x.Quality.Follow).Select(r=>r.Number).Distinct().ToArray();
                var trackedReceipts="";
                if(follow.Length>1500)trackedReceipts=" OR 1=1";
                else if(follow.Length>0)trackedReceipts=" OR H.PDTWHS_NO IN ("+String.Join(",",follow.Select((n,i)=>"@receipt"+i))+")";
                using(var command=Command(String.Format(QualitySql,String.Join(",",names),trackedReceipts))){
                    command.CommandTimeout=6;
                    command.Parameters.Add("@site",SqlDbType.VarChar,32).Value=Site.Alpha.Code;
                    for(int i=0;i<batch.Length;i++)command.Parameters.Add(names[i],SqlDbType.VarChar,256).Value=batch[i];
                    if(follow.Length<=1500)for(int i=0;i<follow.Length;i++)command.Parameters.Add("@receipt"+i,SqlDbType.VarChar,256).Value=follow[i];
                    using(var r=command.ExecuteReader()){
                        while(r.Read()){
                            var decision=Verdict(Text(r,6));
                            if(decision!="" && decision!="불합격" && decision!="합격" && Quantity(r,7)!=0)
                                QualityDiagnostic="ERP 판정 코드 확인 필요 · 해당 건 보류";
                            if(Text(r,15)==""){QualityDiagnostic="품명 미확인 수입검사 반영 보류";continue;}
                            result.Add(new Inspection{Name=Text(r,15),Code=Text(r,0),Day=ReceiptReport.Day(r[1]),Number=Text(r,2),Seq=Text(r,3),
                                Received=Quantity(r,4),Supplier=Text(r,5),Decision=decision,Bad=Quantity(r,7),
                                Date=ReceiptReport.Day(r[8]),Type=r.IsDBNull(9)?Text(r,13):Text(r,9),Reason=Text(r,10),Action=Text(r,11),Inspector=r.IsDBNull(12)?Text(r,14):Text(r,12)});
                        }
                    }
                }
            }
            return result;
        }
    }
}
