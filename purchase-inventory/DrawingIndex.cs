using System;
using System.IO;
using System.Threading;
using System.Threading.Tasks;
using System.Collections.Generic;
using System.Windows.Forms;

namespace PurchaseInventory
{
    // Only names and paths are indexed. Opening the selected file is deferred until preview.
    internal sealed class DrawingIndex
    {
        private readonly Dictionary<string,string> entries = new Dictionary<string,string>(StringComparer.OrdinalIgnoreCase);
        internal int Files, Duplicates, Skipped;
        internal bool Missing;
        private DrawingIndex uploads;
        internal bool FallbackMissing;
        internal static DrawingIndex Combined(string root,string direct,CancellationToken token)
        {
            var map=Scan(root,token);
            if(String.IsNullOrEmpty(direct))return map;
            var files=Scan(direct,token,true);
            map.uploads=files;
            map.FallbackMissing=map.Missing;
            map.Missing=map.Missing && files.Missing;
            var basePath=Path.GetFullPath(root).TrimEnd(Path.DirectorySeparatorChar)+Path.DirectorySeparatorChar;
            if(!(Path.GetFullPath(direct)+Path.DirectorySeparatorChar).StartsWith(basePath,StringComparison.OrdinalIgnoreCase)){
                map.Files+=files.Files;map.Duplicates+=files.Duplicates;map.Skipped+=files.Skipped;
            }
            return map;
        }
        internal static DrawingIndex Scan(string root,CancellationToken token,bool topOnly=false)
        {
            var index=new DrawingIndex();
            if (!Directory.Exists(root)) { index.Missing=true; return index; }
            var folders=new Stack<DirectoryInfo>();
            folders.Push(new DirectoryInfo(root));
            while(folders.Count>0)
            {
                token.ThrowIfCancellationRequested();
                var folder=folders.Pop();
                try
                {
                    foreach(var file in folder.EnumerateFileSystemInfos())
                    {
                        token.ThrowIfCancellationRequested();
                        var attrs=file.Attributes;
                        if ((attrs & FileAttributes.ReparsePoint)!=0) { index.Skipped++; continue; }
                        if ((attrs & FileAttributes.Directory)!=0)
                        {
                            if(!topOnly)folders.Push((DirectoryInfo)file);
                            continue;
                        }
                        if (!DrawingFiles.Supported(file.Extension)) continue;
                        var stem=DrawingFiles.FileStem(file.Name);
                        if (String.IsNullOrEmpty(stem)) continue;
                        ++index.Files;
                        if (index.entries.TryGetValue(stem,out string prior))
                        {
                            if (prior!=null) ++index.Duplicates;
                            index.entries[stem]=null;
                        }
                        else index.entries[stem]=file.FullName;
                    }
                }
                catch(UnauthorizedAccessException) { ++index.Skipped; }
                catch(System.Security.SecurityException) { ++index.Skipped; }
                catch(IOException) { ++index.Skipped; }
            }
            return index;
        }
        internal string Lookup(string code,bool allowLegacy=true)
        {
            // A manual upload belongs to the selected code, ahead of automatic matches.
            var direct=uploads?.Lookup(code,false);
            if(direct!=null)return direct;
            // Prefer the current spelling. An ambiguous exact match must never fall back.
            if (!entries.TryGetValue(DrawingFiles.Stem(code),out var path) &&
                (!allowLegacy || !code.Contains("/") || !entries.TryGetValue(DrawingFiles.LegacyStem(code),out path)))
                return null;
            if (path==null) throw new InvalidDataException("같은 품번의 도면이 여러 개입니다.\n하위 폴더까지 확인해 한 파일만 남겨 주세요.");
            return path;
        }
    }

    internal sealed partial class MainForm
    {
        private string indexedFolder;
        private CancellationTokenSource indexStop;
        private FileSystemWatcher indexWatcher,uploadWatcher;
        private Task<DrawingIndex> indexTask;
        private readonly System.Windows.Forms.Timer indexTimer=new System.Windows.Forms.Timer{Interval=500};
        private DateTime lastScan;
        private long changedAt;
        private Label indexLabel;

        private void SetupIndex()
        {
            indexLabel=Label(drawingBox,"",0,3,152,28,9,true,Teal);
            indexLabel.TextAlign=System.Drawing.ContentAlignment.MiddleRight;
            indexTimer.Tick+=(s,e)=>{
                if (dialogOpen || busy || drawLoading || indexTask==null || !indexTask.IsCompleted) return;
                long change=Interlocked.Read(ref changedAt);
                if (change!=0 && DateTime.UtcNow.Ticks-change<TimeSpan.TicksPerSecond) return;
                if (change==0 && DateTime.UtcNow-lastScan<TimeSpan.FromMinutes(indexWatcher==null ? 1 : 5)) return;
                RestartIndex();
            };
            Shown+=(s,e)=>{ indexTimer.Start(); DisplayDrawing(); };
        }

        private void IndexChanged(object sender,EventArgs args)
        {
            Interlocked.Exchange(ref changedAt,DateTime.UtcNow.Ticks);
        }

        private void StopIndex()
        {
            indexStop?.Cancel();
            indexStop?.Dispose();
            indexStop=null;
            uploadWatcher?.Dispose();uploadWatcher=null;
            if (indexWatcher!=null) { indexWatcher.Dispose(); indexWatcher=null; }
        }

        private void RestartIndex()
        {
            indexedFolder=null;
            DisplayDrawing(0,true);
        }

        private async void StartIndex(string root)
        {
            StopIndex();
            indexedFolder=root;
            Interlocked.Exchange(ref changedAt,0);
            indexStop=new CancellationTokenSource();
            var token=indexStop.Token;
            indexLabel.Text="하위 폴더 확인 중…";
            var direct=DirectFolder;
            FileSystemWatcher Watch(string path,bool recursive){
                FileSystemWatcher watcher=null;
                try{
                    if(!Directory.Exists(path))return null;
                    watcher=new FileSystemWatcher(path){IncludeSubdirectories=recursive,
                        NotifyFilter=NotifyFilters.FileName|NotifyFilters.DirectoryName|NotifyFilters.LastWrite};
                    watcher.Created+=IndexChanged;watcher.Deleted+=IndexChanged;watcher.Changed+=IndexChanged;
                    watcher.Renamed+=IndexChanged;watcher.Error+=IndexChanged;watcher.EnableRaisingEvents=true;
                    return watcher;
                }catch(Exception){watcher?.Dispose();return null;}
            }
            var job=Task.Run(()=>{
                var watcher=Watch(root,true);
                var local=Watch(direct,false);
                try{return Tuple.Create(DrawingIndex.Combined(root,direct,token),watcher,local);}
                catch{watcher?.Dispose();local?.Dispose();throw;}
            });
            indexTask=ReadIndex(job);
            try
            {
                var ready=await job;
                if (token.IsCancellationRequested || IsDisposed || Disposing)
                {
                    ready.Item2?.Dispose();ready.Item3?.Dispose();
                    return;
                }
                indexWatcher=ready.Item2;uploadWatcher=ready.Item3;
                lastScan=DateTime.UtcNow;
                var map=ready.Item1;
                indexLabel.Text=map.Missing ? (chosenFolder=="" && sampleLocation=="" ? "도면 폴더 지정" : "폴더 연결 확인") :
                    "도면 "+Q(map.Files)+"개"+(map.Duplicates>0 ? " · 중복 "+Q(map.Duplicates) : "")+(map.Skipped>0 ? " · 일부 제외" : "");
                drawTip.SetToolTip(indexLabel,root+"\n하위 폴더 포함  ·  중복 품번 "+Q(map.Duplicates)+"개  ·  접근 불가 또는 링크 "+Q(map.Skipped)+"개");
            }
            catch(Exception)
            {
                if (!token.IsCancellationRequested && !IsDisposed)
                {
                    lastScan=DateTime.UtcNow;
                    indexLabel.Text="폴더 연결 확인";
                }
            }
        }

        private static async Task<DrawingIndex> ReadIndex(Task<Tuple<DrawingIndex,FileSystemWatcher,FileSystemWatcher>> task)
        {
            return (await task.ConfigureAwait(false)).Item1;
        }
    }
}
