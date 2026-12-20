$ErrorActionPreference='Stop'
Set-Location $PSScriptRoot
foreach($lib in 'Microsoft.CodeAnalysis','Microsoft.CodeAnalysis.CSharp'){
[void][Reflection.Assembly]::LoadFrom((Join-Path $PSHOME "$lib.dll"))
}
$refs=[System.Collections.Generic.List[Microsoft.CodeAnalysis.MetadataReference]]::new()
$base=Join-Path $PSScriptRoot '../.refs/microsoft.netframework.referenceassemblies.net48/build/.NETFramework/v4.8'
foreach($lib in 'mscorlib','System','System.Core','System.Drawing','System.Windows.Forms','WindowsBase','UIAutomationClient','UIAutomationTypes','Accessibility'){
$refs.Add([Microsoft.CodeAnalysis.MetadataReference]::CreateFromFile((Join-Path $base "$lib.dll")))
}
$trees=[System.Collections.Generic.List[Microsoft.CodeAnalysis.SyntaxTree]]::new()
$src=@('Core.cs','Grid.cs','Pop.cs','App.cs','UpdateUI.cs','Update.cs','Settings.cs')
$kind=[Microsoft.CodeAnalysis.OutputKind]::WindowsApplication
foreach($file in $src){$trees.Add([Microsoft.CodeAnalysis.CSharp.CSharpSyntaxTree]::ParseText([IO.File]::ReadAllText((Join-Path $PSScriptRoot $file))))}
$options=[Microsoft.CodeAnalysis.CSharp.CSharpCompilationOptions]::new($kind).WithPlatform([Microsoft.CodeAnalysis.Platform]::X86).WithDeterministic($true).WithOptimizationLevel([Microsoft.CodeAnalysis.OptimizationLevel]::Release)
$exe='PopAssistant'
$build=[Microsoft.CodeAnalysis.CSharp.CSharpCompilation]::Create($exe,$trees,$refs,$options)
$f=[IO.File]::Create((Join-Path $PSScriptRoot "$exe.exe"))
try{$r=$build.Emit($f)} finally{$f.Dispose()}
$r.Diagnostics | Where-Object {$_.Severity -ge [Microsoft.CodeAnalysis.DiagnosticSeverity]::Warning} | ForEach-Object {"$_"}
if(!$r.Success){throw 'Build failed'}
