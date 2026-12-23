using System;
using System.Collections.Generic;
using System.Drawing;
using System.Globalization;
using System.IO;
using System.Linq;
using System.Windows.Forms;

namespace PurchaseInventory
{
    internal sealed class ReceiptLine
    {
        internal readonly string Date, Supplier, Project, Purchase;
        internal readonly decimal Quantity;
        internal ReceiptLine(string date,decimal quantity,string supplier,string project,string purchase="")
        {
            Date=date;
            Purchase=String.IsNullOrWhiteSpace(purchase) ? "—" : purchase;
            Quantity=quantity;
            Supplier=String.IsNullOrWhiteSpace(supplier) ? "—" : supplier;
            Project=String.IsNullOrWhiteSpace(project) ? "—" : project;
        }
    }

    internal sealed class ReceiptReport
    {
        internal bool ByName;
        internal readonly List<ReceiptLine> Lines=new List<ReceiptLine>();
        private readonly Dictionary<string,decimal> stock=new Dictionary<string,decimal>();
        private decimal issued;
        internal decimal? OnHand => stock.Count==0 ? (decimal?)null : Total-issued;
        internal decimal Total => stock.Values.Sum();
        internal static string Day(object value)
        {
            if(value is DateTime) return ((DateTime)value).ToString("yyyy-MM-dd",CultureInfo.InvariantCulture);
            string raw=Convert.ToString(value,CultureInfo.InvariantCulture).Trim();
            DateTime date;
            if(DateTime.TryParseExact(raw,new[]{"yyyyMMdd","yyyy-MM-dd","yyyy/MM/dd","yyyy.MM.dd"},
                CultureInfo.InvariantCulture,DateTimeStyles.None,out date)) return Day(date);
            return raw=="" ? "일자 미상" : raw;
        }
        internal void AddStock(string day,decimal value,decimal outgoing=0)
        {
            stock.TryGetValue(day,out var before);
            stock[day]=before+value;
            issued+=outgoing;
        }
        internal decimal? StockFor(string day)
        {
            if(day==null) return stock.Count==0 ? (decimal?)null : Total;
            return stock.TryGetValue(day,out var qty) ? qty : (decimal?)null;
        }
        internal static string Compare(int rows,decimal slips,decimal? posted)
        {
            if(rows==0) return posted.GetValueOrDefault()==0 ? "입고전표 없음" : "전표 없음 · 재고 기록 확인 필요";
            if(!posted.HasValue) return "재고 기록 없음";
            return posted.Value==slips ? "수량 일치" : "수량 차이 확인 필요";
        }
    }
}
