using System;
using System.IO;
using System.Drawing;
using System.Threading;
using Windows.Foundation;
using Windows.Storage.Streams;
using Windows.Data.Pdf;
namespace PurchaseInventory {
 internal static class WindowsPdf {
    // Called only from the MTA worker, never on the UI thread.
    static void Wait(IAsyncInfo operation) {
        var limit=System.Diagnostics.Stopwatch.StartNew();
        while(operation.Status==AsyncStatus.Started){
            if(limit.ElapsedMilliseconds>30000){operation.Cancel();throw new TimeoutException("Windows PDF 처리 시간이 초과되었습니다.");}
            Thread.Sleep(10);
        }
        if(operation.Status==AsyncStatus.Error)throw operation.ErrorCode;
        if(operation.Status!=AsyncStatus.Completed)throw new IOException("Windows PDF 처리가 취소되었습니다.");
    }
    static T Get<T>(IAsyncOperation<T> work){Wait(work);return work.GetResults();}
    internal static DrawingPage Render(byte[] pdf, int index){
        using(var input=new InMemoryRandomAccessStream())
        using(var output=new InMemoryRandomAccessStream()){
            using(var writer=new DataWriter(input)){
                writer.WriteBytes(pdf);
                if(Get(writer.StoreAsync())!=pdf.Length)throw new IOException("페이지를 읽지 못했습니다.");
                writer.DetachStream();
            }
            input.Seek(0);
            var doc=Get(PdfDocument.LoadFromStreamAsync(input));
            if(index<0 || index>=doc.PageCount)throw new InvalidDataException("PDF 페이지가 없습니다.");
            using(var page=doc.GetPage((uint)index)){
                var size=page.Size;
                double scale=3000.0/Math.Max(size.Width,size.Height);
                var task=page.RenderToStreamAsync(output,new PdfPageRenderOptions{
                    DestinationWidth=(uint)Math.Max(1,Math.Round(size.Width*scale)),
                    DestinationHeight=(uint)Math.Max(1,Math.Round(size.Height*scale))});
                Wait(task);task.GetResults();
            }
            output.Seek(0);
            if(output.Size<100||output.Size>64000000)throw new IOException("도면 이미지 크기 오류");
            using(var reader=new DataReader(output)){
                uint n=(uint)output.Size;
                if(Get(reader.LoadAsync(n))!=n)throw new IOException("이미지 처리가 완료되지 않았습니다.");
                var pixels=new byte[n];reader.ReadBytes(pixels);reader.DetachStream();
                using(var stream=new MemoryStream(pixels))
                using(var img=new Bitmap(stream)){
                    
                    return new DrawingPage(new Bitmap(img),index,(int)doc.PageCount);
                }
            }
        }
    }
 }
}
