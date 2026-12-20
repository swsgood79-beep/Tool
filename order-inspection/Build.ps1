$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
[void][IO.Directory]::CreateDirectory((Join-Path $PSScriptRoot "test-copy"))
foreach ($lib in 'Microsoft.CodeAnalysis','Microsoft.CodeAnalysis.CSharp') {
 [void][Reflection.Assembly]::LoadFrom((Join-Path $PSHOME "$lib.dll"))
}
$referencePath = Join-Path $PSScriptRoot '../.refs/microsoft.netframework.referenceassemblies.net48/build/.NETFramework/v4.8'
$references = [System.Collections.Generic.List[Microsoft.CodeAnalysis.MetadataReference]]::new()
foreach ($name in @('mscorlib','System','System.Core','System.Data','System.Xml','System.Drawing','System.Windows.Forms')) {
    $references.Add([Microsoft.CodeAnalysis.MetadataReference]::CreateFromFile((Join-Path $referencePath "$name.dll")))
}
$trees = [System.Collections.Generic.List[Microsoft.CodeAnalysis.SyntaxTree]]::new()
$sources = @('App.cs','Parts.cs','Orders.cs','InspectionDocument.cs','Preview.cs','Update.cs','Notes.cs','Edit.cs')
$kind=[Microsoft.CodeAnalysis.OutputKind]::WindowsApplication
$target="test-copy/공정검사 성적서.exe"
$assembly="OrderInspection"
foreach ($name in $sources) {
    $source = [IO.File]::ReadAllText((Join-Path $PSScriptRoot $name))
    $trees.Add([Microsoft.CodeAnalysis.CSharp.CSharpSyntaxTree]::ParseText($source))
}
$options = [Microsoft.CodeAnalysis.CSharp.CSharpCompilationOptions]::new($kind)
$options = $options.WithDeterministic($true).WithOptimizationLevel([Microsoft.CodeAnalysis.OptimizationLevel]::Release)
$compilation = [Microsoft.CodeAnalysis.CSharp.CSharpCompilation]::Create($assembly,$trees,$references,$options)
$stream = [IO.File]::Create((Join-Path $PSScriptRoot $target))
try { $emitted = $compilation.Emit($stream) } finally { $stream.Dispose() }
$emitted.Diagnostics | Where-Object { $_.Id -ne "CS1701" } | ForEach-Object { "$_" }
if (!$emitted.Success) { throw 'Build failed' }
