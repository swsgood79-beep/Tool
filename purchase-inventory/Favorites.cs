using System;
using System.Collections.Generic;
using System.Linq;
using System.Windows.Forms;

namespace PurchaseInventory
{
    internal sealed partial class MainForm
    {
        private readonly Button favoriteView;
        private Button editFavorites;
        private bool showingFavorites=true;
        private int favoriteCount;
        private Dictionary<string,Item> favorites=ItemListFile.Empty();

        private void RecountFavorites()
        {
            favoriteCount=favorites.Keys.Count(code=>!removed.ContainsKey(code));
        }

        private string FavoritesHint()
        {
            return favoriteCount==0 ?
                "‘ERP 전체목록’에서 품번을 검색하고 체크한 뒤 ‘사용 품목에 추가’를 누르세요." :
                "사용 품목 "+Q(favoriteCount)+"개 · ‘검색’ 또는 Enter로 사용 품목 안에서만 찾습니다.";
        }

        private void SearchActiveList()
        {
            if (busy || !showingFavorites) return;
            appliedSearch=SearchCriteria();
            ClearSelectionMarks();
            FilterList();
            RenderRows();
            Inform(items.Count==0 ? "사용 품목에 검색 결과가 없습니다. 새 품번은 ‘ERP 전체목록’에서 찾으세요." :
                "사용 품목 "+Q(favoriteCount)+"개 중 "+Q(items.Count)+"개 표시 · ‘사용 품목’을 누르면 전체 목록을 봅니다.");
        }

        private void ShowFavorites()
        {
            if (busy) return;
            lowOnly=false;
            ClearSearch();
            if (!sampleMode && !connected && lastSource!="")
            {
                ShowSavedList();
                return;
            }
            if (showingFavorites && shownSource!="")
            {
                SearchActiveList();
                Inform(FavoritesHint());
                return;
            }
            LoadPage(ItemSearch.Empty,favoritesOnly:true);
        }

        // Keep ERP descriptive fields from the selected entry. Fetch current balances only for saved codes.
        private static List<ItemResult> FavoriteRows(ICatalog db,Dictionary<string,Item> saved)
        {
            var rows=new List<ItemResult>(saved.Count);
            var list=saved.Values.OrderBy(item=>item.Code,StringComparer.OrdinalIgnoreCase).ToArray();
            for(int start=0;start<list.Length;start+=ErpDatabase.BatchSize)
            {
                var batch=new ArraySegment<Item>(list,start,Math.Min(ErpDatabase.BatchSize,list.Length-start));
                var totals=db.Snapshots(shownSite.Code,batch.Select(item=>item.Code).ToArray());
                foreach(var item in batch)
                    rows.Add(new ItemResult(item,totals[InventoryStore.Key(shownSite.Code,item.Code)]));
            }
            return rows;
        }

        private void ChangeFavorites()
        {
            if (busy || marked.Count==0 || shownSource=="" ||
                sampleMode!=(shownSource==SampleCatalog.DemoSource)) return;
            var store=Store(shownSource);
            var local=store.Favorites;
            bool remove=showingFavorites;
            var batch=items.Where(row=>marked.Contains(row.Item.Code)).Select(row=>row.Item).ToList();
            if (batch.Count==0) return;
            int index=SelectedIndex, first=FirstVisible;
            int added=batch.Count(item=>!favorites.ContainsKey(item.Code) || removed.ContainsKey(item.Code));
            if (!remove)
            {
                string source=shownSource, erpFolder=folder;
                bool isSample=sampleMode;
                Run("선택한 품번을 사용 품목으로 옮기는 중…",()=>{
                    var records=store.Load();
                    var planned=local.Read(records);
                    foreach (var item in batch) planned[item.Code]=item;
                    using (var db=Open(isSample,erpFolder))
                    {
                        if (db.SourceKey!=source)
                            throw new System.IO.InvalidDataException("ERP 연결이 변경되었습니다. 다시 검색하세요.");
                        var page=new CatalogPage { Minimums=store.Minimums, Source=source, FavoritesOnly=true, Counts=records,
                            Removed=store.Removed.Read(), Waiting=store.PendingOrders(), Rows=FavoriteRows(db,planned) };
                        page.Favorites=local.Change(batch,false,records);
                        if(batch.Any(i=>page.Removed.ContainsKey(i.Code)))
                            page.Removed=store.Removed.Change(batch,true);
                        return page;
                    }
                },page=>{
                    ClearSearch();
                    Apply(page,ItemSearch.Empty);
                    Inform((added==0 ? "이미 사용 중인 품번입니다." : "사용 품목에 "+Q(added)+"개를 추가했습니다.")+
                        "  ·  새 품번을 더 찾으려면 ‘ERP 전체목록’을 누르세요.");
                    BeginInvoke((Action)(()=>{ if (!IsDisposed && !busy) SearchBox.Focus(); }));
                });
                return;
            }
            Run("사용 품목에서 빼는 중…",()=>local.Change(batch,true,counts),saved=>{
                favorites=saved;
                RecountFavorites();
                ClearSelectionMarks();
                catalog.RemoveAll(row=>!saved.ContainsKey(row.Item.Code));
                if (favoriteCount==0) { appliedSearch=ItemSearch.Empty; ClearSearch(); }
                FilterList();
                RenderRows(index,first);
                Inform("사용 품목에서 "+Q(batch.Count)+"개를 뺐습니다. ERP와 실사·입고·납품 기록은 유지됩니다.");
            });
        }
    }
}
