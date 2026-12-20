$ErrorActionPreference='Stop'
Set-Location $PSScriptRoot
[void][IO.Directory]::CreateDirectory((Join-Path $PSScriptRoot "build"))
foreach($lib in 'Microsoft.CodeAnalysis','Microsoft.CodeAnalysis.CSharp') { [void][Reflection.Assembly]::LoadFrom((Join-Path $PSHOME "$lib.dll")) }
$refs=[System.Collections.Generic.List[Microsoft.CodeAnalysis.MetadataReference]]::new()
$net48=Join-Path $PSScriptRoot '../.refs/microsoft.netframework.referenceassemblies.net48/build/.NETFramework/v4.8'
foreach($lib in 'mscorlib','System','System.Core','System.Data','System.Drawing','System.Windows.Forms','System.Xml','System.Web.Extensions','System.Security','System.Configuration','System.Runtime.Serialization'){
 $refs.Add([Microsoft.CodeAnalysis.MetadataReference]::CreateFromFile((Join-Path $net48 "$lib.dll")))
}
$trees=[System.Collections.Generic.List[Microsoft.CodeAnalysis.SyntaxTree]]::new()
$src=[IO.File]::ReadAllText("$PSScriptRoot/src/Viewer.cs")
$trees.Add([Microsoft.CodeAnalysis.CSharp.CSharpSyntaxTree]::ParseText($src))
$trees.Add([Microsoft.CodeAnalysis.CSharp.CSharpSyntaxTree]::ParseText([IO.File]::ReadAllText("$PSScriptRoot/src/Update.cs")))
$options=[Microsoft.CodeAnalysis.CSharp.CSharpCompilationOptions]::new([Microsoft.CodeAnalysis.OutputKind]::WindowsApplication).WithMainTypeName('Viewer').WithDeterministic($true).WithOptimizationLevel([Microsoft.CodeAnalysis.OptimizationLevel]::Release)
$prog=[Microsoft.CodeAnalysis.CSharp.CSharpCompilation]::Create('PendingMobile',$trees,$refs,$options)
$resources=[System.Collections.Generic.List[Microsoft.CodeAnalysis.ResourceDescription]]::new()
$resources.Add([Microsoft.CodeAnalysis.ResourceDescription]::new('index.html',[Func[IO.Stream]]{[IO.File]::OpenRead("$PSScriptRoot/src/index.html")},$true))
$resources.Add([Microsoft.CodeAnalysis.ResourceDescription]::new('Guide.txt',[Func[IO.Stream]]{[IO.File]::OpenRead("$PSScriptRoot/src/Guide.txt")},$true))
$f=[IO.File]::Create("$PSScriptRoot/build/PendingMobile.exe")
try { $result=$prog.Emit($f,$null,$null,$null,$resources) } finally { $f.Dispose() }
$result.Diagnostics | ForEach-Object {"$_"}
if(!$result.Success){throw 'Build failed'}
