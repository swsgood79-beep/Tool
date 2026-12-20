using System;
using System.Collections.Generic;
using System.Linq;
using System.Globalization;
using System.Text.RegularExpressions;
namespace AlphaSpecs {
    internal static class PartCategory
    {
        private static readonly Regex[] Names = {
            new Regex(@"^(?:LMGUIDE|LM가이드|LMRAIL|LMBLOCK|LM블록|LM레일|LINEARGUIDE|GUIDERAIL|GUIDEBLOCK)(?:RAIL|BLOCK|레일|블록|ASSY|[ABLR]|[12])?$"),
            new Regex(@"^(?:BALLSCREW|볼스크류|볼스크루|BSCREW)(?:ASSY|[ABLR]|[12])?$"),
            new Regex(@"^(?:SENSOR|센서|PHOTOSENSOR|근접센서|포토센서)(?:[ABC]|[0-9]+|[+-])?$"),
            null, // Group 5 is a handwritten field only.
            new Regex(@"^(?:COUPLING|커플링|카플링|커플링조립)(?:ASSY|[ABLR]|[12])?$"),
            new Regex(@"^(?:(?:TIMING|DRIVE|DRIVEN|MOTOR|IDLE|IDLER|SCREW|타이밍|모터|스크류)?(?:BELT|벨트))(?:ASSY|[ABLR]|[12])?$")
            ,new Regex(@"^(?:(?:SERVO|PLANETARY|유성|모터|정밀)?(?:감속기|감속기어|REDUCER|GEARBOX|GEARHEAD|GEARREDUCER|SPEEDREDUCER|감속기ASSY|REDUCTIONGEAR))(?:ASSY|[ABLR]|[12])?$")
        };
        internal static readonly string[] Labels={"","부품검사","L/M GUIDE","BALL SCREW","SENSOR","MOTOR","COUPLING","PULLEY / BELT","감속기"};
        private static string NormalName(Part part)
        {
            string name = Regex.Replace(part.Name.ToUpperInvariant(), @"[\s\-_/\.()']", "");
            return Regex.Replace(name,@"(?:사급품|사급|지급품|외주품)$","");
        }
        internal static bool IsRail(Part part)
        {
            return part.Group==2 && Regex.IsMatch(NormalName(part),
                @"^(?:LMRAIL|LM레일|LMGUIDE(?:RAIL|레일)|LM가이드(?:RAIL|레일)|LINEARGUIDE(?:RAIL|레일)|GUIDERAIL)(?:ASSY|[ABLR12])?$");
        }
        internal static int For(Part part)
        {
            string name=NormalName(part);
            // Match the ERP item name only, regardless of prefix or product series.
            if((part.Name??"").TrimEnd().EndsWith("PULLEY",StringComparison.OrdinalIgnoreCase))return 7;
            if(name=="LMGUIDE블록"||name=="LMGUIDE레일"||name=="LM가이드블록")return 2;
            if(Regex.IsMatch(name,@"^(?:SENSOR|센서)(?:내장|외장|PHOTO|표준|근접)$"))return 4;
            for (int index = 0; index < Names.Length; index++)
                if (Names[index]!=null && Names[index].IsMatch(name)) return index + 2;
            return 0;
        }
    }
    internal static class Motor
    {
        internal const string Brands="미쯔비시 · 파나소닉 · 야스카와";
        internal const string Options="□ 미쯔비시   □ 파나소닉   □ 야스카와   □ 사급품없음     용량(　　　　　　　　)";
        internal static void Prepare(Sheet sheet){
            if(sheet.Parts.Any(p=>p.FormOnly))return;
            sheet.Parts.Add(new Part("제조사 / 용량","","사급품없음 · 용량 수기"){Group=5,FormOnly=true,Selected=true});
        }
    }
    internal sealed class ReportRow
    {
        internal readonly string Label, Value, Choices;
        internal readonly bool Heading;
        internal int Group;
        internal string Key;
        internal bool MotorOptions, AutomaticPart;
        internal ReportRow Identify(int group,string key){
            Group=group;Key=key;return this;
        }

        private ReportRow(string label, string value, string choices, bool heading)
        {
            Label = label;
            Value = value;
            Choices = choices;
            Heading = heading;
        }

        internal static ReportRow Title(string label) { return new ReportRow(label, "", "", true); }
        internal static ReportRow Field(string label, string value, string choices) { return new ReportRow(label, value, choices, false); }
    }

    internal static class InspectionPlan
    {
        private const string Confirm = "□ 확인";
        internal static readonly int[] Groups={2,3,4,8,6,7,5};

        private const string Torque = "□ 50　　　　　 □ 60　　　　　 □ 101　　　　　□ 246";

        private const string RailTorqueLabel = "BOLT 체결 토크 확인";
        internal static readonly string RailTorqueKey = "S2-"+EditEntry.Hash(RailTorqueLabel);

        // Read the entire series before the length/options. MB9A must never fall through to MB9.
        private static readonly Regex RailSeries = new Regex(
            @"^\s*([A-Z]+[0-9]+[A-Z]*)\s*(?=$|[-_#(]|\s+[0-9]+L\b)",
            RegexOptions.IgnoreCase|RegexOptions.CultureInvariant);
        private static string RailTorque(List<Part> parts){
            string result=null;
            foreach(var part in parts.Where(PartCategory.IsRail)){
                var match=RailSeries.Match(part.Code??"");
                if(!match.Success)return null;
                string value;
                switch(match.Groups[1].Value.ToUpperInvariant()){
                    case "MB9A": case "MBT12A": case "MBT15A":
                        value="없음"; break;
                    case "MB9": // M3 uses the same printed setting as M4.
                    case "MBT12": case "MBT15":
                    case "RSX12": case "RSX12W": case "RSX15": case "RSX15W":
                    case "S15": case "SR15":
                    case "SRS12": case "SRS12W": case "SRS15": case "SRS15W":
                        value="50(M4)"; break;
                    case "S20": case "SR20":
                        value="60(M5)"; break;
                    case "HSR25R": case "S25": case "SR25": case "SR30":
                        value="101(M6)"; break;
                    case "HSR30": case "SHS30":
                        value="246(M8)"; break;
                    default: return null;
                }
                // There is only one LM torque row for the selected rails.
                if(result!=null && result!=value)return null;
                result=value;
            }
            return result;
        }

        private const string CouplingTorqueLabel = "COUPLING BOLT 체결 토크 확인";
        // Keep the original template identifier even if a user renames the torque row.
        internal static readonly string CouplingTorqueKey = "S6-"+EditEntry.Hash(CouplingTorqueLabel);
        private static readonly Regex SType = new Regex(@"^[^-]+-\s*[0-9]*S[A-Z0-9]*\s*(?:-|$)",
            RegexOptions.IgnoreCase|RegexOptions.CultureInvariant);
        private static readonly Regex CouplingSize = new Regex(@"(?<![0-9.])([0-9]+(?:\.[0-9]+)?)\s*C(?![A-Z0-9])",
            RegexOptions.IgnoreCase|RegexOptions.CultureInvariant);

        private static string CouplingTorque(string robot,List<Part> parts){
            if(!SType.IsMatch(robot??""))return null;
            string torque=null;
            foreach(var part in parts){
                bool found=false;
                foreach(Match match in CouplingSize.Matches(part.Code+" / "+part.Spec)){
                    decimal size;
                    if(!decimal.TryParse(match.Groups[1].Value,NumberStyles.AllowDecimalPoint,
                        CultureInfo.InvariantCulture,out size)||size<=0)return null;
                    string value=size<64?"50(M4)":size<80?"60(M5)":"101(M6)";
                    if(torque!=null&&torque!=value)return null;
                    torque=value;
                    found=true;
                }
                if(!found)return null;
            }
            return torque;
        }

        internal static List<ReportRow> Rows(Sheet sheet,List<EditEntry> edits=null){
            var template=Template(edits);
            if(!sheet.Parts.Any(x=>x.Selected&&x.Group>0))
                throw new InvalidOperationException("인쇄할 부품을 선택하세요.");

            var rows=new List<ReportRow>();
            int sectionNumber=0;
            foreach(var section in template.GroupBy(row=>row.Group)){
                var parts=sheet.Parts.Where(part=>part.Selected&&part.Group==section.Key).ToList();
                if(section.Key!=1&&parts.Count==0)continue;
                foreach(var row in section){
                    if(row.Heading){
                        rows.Add(ReportRow.Title((++sectionNumber)+"    "+row.Label).Identify(row.Group,row.Key));
                    }else if(row.AutomaticPart){
                        foreach(var part in parts){
                            string label=row.Label;
                            if(label==AutomaticLabel)label=part.Name==""?"부품 규격":part.Name;
                            rows.Add(ReportRow.Field(label,part.Value,row.Choices).Identify(row.Group,row.Key));
                        }
                    }else if(row.Key==RailTorqueKey||row.Key==CouplingTorqueKey){
                        var torque=row.Key==RailTorqueKey?RailTorque(parts):CouplingTorque(sheet.Robot,parts);
                        rows.Add(torque==null?row:ReportRow.Field(row.Label,torque,row.Choices).Identify(row.Group,row.Key));
                    }else rows.Add(row);
                }
            }
            return rows;
        }

        internal const string AutomaticLabel="ERP 부품명";
        internal const string AutomaticValue="로봇별 ERP 품번과 규격 자동 입력";

        internal static List<ReportRow> Template(List<EditEntry> edits=null){
            return EditEntry.Apply(Original(),edits);
        }

        private static List<ReportRow> Original(){
            var rows=new List<ReportRow>();
            rows.Add(ReportRow.Title("부품검사").Identify(1,""));
            rows.Add(ReportRow.Field("각 부품 육안검사 (긁힘, 찍힘, 얼룩)","",Confirm));
            foreach(int group in Groups){
                rows.Add(ReportRow.Title(PartCategory.Labels[group]+" 조립").Identify(group,""));
                if(group==5){
                    var options=ReportRow.Field("MOTOR 제조사 / 용량",Motor.Options,"");
                    options.MotorOptions=true;
                    rows.Add(options);
                    rows.Add(ReportRow.Field("MOTOR 방향 확인","",Confirm));
                    continue;
                }
                var automaticPart=ReportRow.Field(AutomaticLabel,AutomaticValue,Confirm).Identify(group,"ERP-"+group);
                automaticPart.AutomaticPart=true;
                rows.Add(automaticPart);
                if(group==2){
                    rows.Add(ReportRow.Field("L/M BLOCK 그리스 도포 유무","",Confirm));
                    rows.Add(ReportRow.Field("L/M RAIL 간 평행 측정","기준 0.01 mm 이하",Confirm));
                    rows.Add(ReportRow.Field(RailTorqueLabel,Torque,Confirm).Identify(group,RailTorqueKey));
                }
                if(group==3){
                    rows.Add(ReportRow.Field("BALL SCREW 그리스 도포 유무","",Confirm));
                    rows.Add(ReportRow.Field("RING NUT 체결 토크 확인","기준 700 N",Confirm));
                }
                if(group==4){
                    rows.Add(ReportRow.Field("SENSOR 감지 유무 확인","",Confirm));
                    rows.Add(ReportRow.Field("SENSOR STROKE 확인","",Confirm));
                }
                if(group==6)rows.Add(ReportRow.Field(CouplingTorqueLabel,Torque,Confirm).Identify(group,CouplingTorqueKey));
                if(group==7)rows.Add(ReportRow.Field("BELT TENSION 상태 확인","",Confirm));
            }
            int section=1;
            foreach(var row in rows){
                if(row.Heading)section=row.Group;
                else if(row.Key==null)row.Identify(section,"S"+section+"-"+EditEntry.Hash(row.Label));
            }
            return rows;
        }
    }
}
