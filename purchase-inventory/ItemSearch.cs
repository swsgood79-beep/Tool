using System;
using System.Collections.Generic;
using System.Drawing;
using System.Linq;
using System.Windows.Forms;

namespace PurchaseInventory
{
    // Keep the submitted criteria separate from edits in progress during a stock refresh.
    internal sealed class ItemSearch
    {
        internal static readonly ItemSearch Empty=new ItemSearch("","","",false,false);
        internal readonly string Term,Code,Name;
        internal readonly bool FamilyOnly,ExactName;
        internal bool IsEmpty => Code=="" && Name=="" && Term=="";
        internal ItemSearch(string term,string code,string name,bool familyOnly,bool exactName)
        {
            Term=term.Trim();
            Code=code.Trim();
            Name=name.Trim();
            FamilyOnly=familyOnly && Code!="";
            ExactName=exactName && Name!="";
        }

        internal static string Family(string code)
        {
            int dash=code.IndexOf('-');
            return (dash<=0?code:code.Substring(0,dash)).Trim();
        }

        internal bool Matches(Item item)
        {
            const StringComparison comparison=StringComparison.OrdinalIgnoreCase;
            if(Code!="" && (FamilyOnly ? !String.Equals(Family(item.Code),Code,comparison)
                                        : item.Code.IndexOf(Code,comparison)<0))return false;
            if(Name!="" && (ExactName ? !String.Equals(item.Name.Trim(),Name,comparison)
                                      : item.Name.IndexOf(Name,comparison)<0))return false;
            return Term=="" || item.Matches(Term);
        }
    }

    internal sealed partial class MainForm
    {
        internal readonly ComboBox CodeBox,NameBox;
        internal readonly CheckBox FamilyOnly,ExactName;
        private readonly Button clearSearch;
        private ItemSearch appliedSearch=ItemSearch.Empty;
        // A zero-result search must not empty the pickers. Retain item references
        // from the last full listing without holding the old stock snapshots.
        private List<Item> erpChoices;
        private ItemSearch SearchCriteria() => new ItemSearch(SearchBox.Text,CodeBox.Text,NameBox.Text,
            FamilyOnly.Checked,ExactName.Checked);

        private void ClearSearch()
        {
            SearchBox.Clear();
            CodeBox.Items.Clear();
            NameBox.Items.Clear();
            CodeBox.Text=NameBox.Text="";
            FamilyOnly.Checked=ExactName.Checked=false;
        }

        private void SearchKey(object sender,KeyEventArgs e)
        {
            if(e.KeyCode!=Keys.Enter)return;
            if(sender is ComboBox box && box.DroppedDown)return;
            e.SuppressKeyPress=true;
            Search();
        }

        private CheckBox MatchOption(Control parent,string text,int x)
        {
            var option=new CheckBox { Text=text,Bounds=new Rectangle(x,4,83,24),
                Font=new Font(Font.FontFamily,9),ForeColor=Muted };
            parent.Controls.Add(option);
            return option;
        }

        private ComboBox ChoiceBox(Control parent,string title,int x,int width,CheckBox match,bool code)
        {
            var box=new ComboBox { AccessibleName=title,Left=x,Top=32,Width=width,
                DropDownStyle=ComboBoxStyle.DropDown,DropDownWidth=340,MaxDropDownItems=12,
                ForeColor=Ink,MaxLength=120 };
            box.KeyDown+=SearchKey;
            box.DropDown+=(s,e)=>{
                string typed=box.Text;
                int start=box.SelectionStart,length=box.SelectionLength;
                var choices=Choices(code);
                box.BeginUpdate();
                try{
                    box.Items.Clear();
                    box.Items.AddRange(choices);
                    box.Text=typed;
                    box.Select(Math.Min(start,typed.Length),length);
                }finally{box.EndUpdate();}
            };
            box.SelectionChangeCommitted+=(s,e)=>match.Checked=box.SelectedIndex>=0;
            box.TextUpdate+=(s,e)=>match.Checked=false;
            parent.Controls.Add(box);
            return box;
        }

        internal string[] Choices(bool code)
        {
            // Apply the opposite field, never restrict suggestions to the last search result.
            var other=code ? new ItemSearch(SearchBox.Text,"",NameBox.Text,false,ExactName.Checked)
                           : new ItemSearch(SearchBox.Text,CodeBox.Text,"",FamilyOnly.Checked,false);
            var source=showingFavorites
                ? favorites.Values.Where(i=>!removed.ContainsKey(i.Code))
                : erpChoices??Enumerable.Empty<Item>();
            var text=(code?CodeBox:NameBox).Text.Trim();
            var names=source.Where(other.Matches)
                .Select(i=>code?ItemSearch.Family(i.Code):i.Name.Trim())
                .Where(v=>v.Length>0).Distinct(StringComparer.OrdinalIgnoreCase).ToList();
            // Narrow large dropdowns while typing. A selected value can always be replaced.
            if(text.Length>0 && !names.Contains(text,StringComparer.OrdinalIgnoreCase))
                names.RemoveAll(v=>v.IndexOf(text,StringComparison.OrdinalIgnoreCase)<0);
            names.Sort(TextOrder);
            return names.ToArray();
        }
    }
}
