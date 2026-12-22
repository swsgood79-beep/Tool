$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
[void][IO.Directory]::CreateDirectory((Join-Path $PSScriptRoot "build"))
foreach ($library in @('Microsoft.CodeAnalysis','Microsoft.CodeAnalysis.CSharp')) {
    [void][Reflection.Assembly]::LoadFrom((Join-Path $PSHOME "$library.dll"))
}
$references = [System.Collections.Generic.List[Microsoft.CodeAnalysis.MetadataReference]]::new()
$net48 = Join-Path $PSScriptRoot '../.refs/microsoft.netframework.referenceassemblies.net48/build/.NETFramework/v4.8'
foreach ($library in @('mscorlib','System','System.Core','System.Data','System.Security','System.Drawing','System.Windows.Forms','System.Xml','System.Xml.Linq','Facades/System.Runtime','Facades/System.Runtime.InteropServices.WindowsRuntime','Facades/System.Collections','Facades/System.Threading.Tasks')) {
    $references.Add([Microsoft.CodeAnalysis.MetadataReference]::CreateFromFile((Join-Path $net48 "$library.dll")))
}
foreach ($name in 'Windows.Foundation.FoundationContract','Windows.Foundation.UniversalApiContract') {
    $references.Add([Microsoft.CodeAnalysis.MetadataReference]::CreateFromFile((Join-Path $PSScriptRoot "../.refs/microsoft.windows.sdk.contracts/ref/netstandard2.0/$name.winmd")))
}
$references.Add([Microsoft.CodeAnalysis.MetadataReference]::CreateFromFile((Join-Path $PSScriptRoot "../.refs/system.runtime.windowsruntime/ref/netstandard1.0/System.Runtime.WindowsRuntime.dll")))
$trees = [System.Collections.Generic.List[Microsoft.CodeAnalysis.SyntaxTree]]::new()
$sources = @('Model.cs','FieldErp.cs','Field.cs','FieldView.cs','PhoneStartup.cs','Warehouse.cs','WarehouseUI.cs','Transfer.cs','TransferView.cs','Stock.cs','StockView.cs','Combined.cs','ItemSearch.cs','Quality.cs','QualityErp.cs','QualityView.cs','Details.cs','Receipts.cs','DeliveryHistory.cs','LocalList.cs','Favorites.cs','Drawings.cs','DrawingIndex.cs','DrawingPdf.cs','Erp.cs','Sample.cs','Update.cs','App.cs')
$kind = [Microsoft.CodeAnalysis.OutputKind]::WindowsApplication
$output = 'build/PurchaseInventory.exe'
$entry = 'PurchaseInventory.Program'

foreach ($name in $sources) {
    $trees.Add([Microsoft.CodeAnalysis.CSharp.CSharpSyntaxTree]::ParseText([IO.File]::ReadAllText((Join-Path $PSScriptRoot $name))))
}
$options = [Microsoft.CodeAnalysis.CSharp.CSharpCompilationOptions]::new($kind).WithMainTypeName($entry)
$options = $options.WithDeterministic($true).WithOptimizationLevel([Microsoft.CodeAnalysis.OptimizationLevel]::Release)
$program = [Microsoft.CodeAnalysis.CSharp.CSharpCompilation]::Create('PurchaseInventory',$trees,$references,$options)
$stream = [IO.File]::Create((Join-Path $PSScriptRoot $output))
try { $result = $program.Emit($stream) } finally { $stream.Dispose() }
$result.Diagnostics | Where-Object { $_.Severity -ge [Microsoft.CodeAnalysis.DiagnosticSeverity]::Warning } | ForEach-Object { "$_" }
if (!$result.Success) { throw 'Build failed' }
