$ErrorActionPreference = 'Stop'
$title = $env:ALPHA_RECEIPT_TAB_TITLE
if (-not $title) { exit }

Add-Type -AssemblyName UIAutomationClient
Add-Type -AssemblyName UIAutomationTypes
$ae = [System.Windows.Automation.AutomationElement]
$condition = New-Object -TypeName System.Windows.Automation.PropertyCondition -ArgumentList @(
  [System.Windows.Automation.AutomationElement]::ControlTypeProperty,
  [System.Windows.Automation.ControlType]::TabItem
)
$windows = $ae::RootElement.FindAll([System.Windows.Automation.TreeScope]::Children, [System.Windows.Automation.Condition]::TrueCondition)
foreach ($window in $windows) {
  try {
    $class = $window.Current.ClassName
    if (-not (@('Chrome_WidgetWin_1', 'MozillaWindowClass', 'IEFrame') -contains $class)) { continue }
    $handle = $window.Current.NativeWindowHandle
    if (-not $handle) { continue }
    if ($window.Current.Name -eq $title -or $window.Current.Name.StartsWith($title + ' - ', [StringComparison]::Ordinal)) {
      [Console]::WriteLine([uint32]$handle)
      exit
    }

    $tabs = $window.FindAll([System.Windows.Automation.TreeScope]::Descendants, $condition)
    foreach ($tab in $tabs) {
      if ($tab.Current.Name -ne $title) { continue }
      $selection = $null
      if ($tab.TryGetCurrentPattern([System.Windows.Automation.SelectionItemPattern]::Pattern, [ref]$selection)) {
        $view = $null
        if ($window.TryGetCurrentPattern([System.Windows.Automation.WindowPattern]::Pattern, [ref]$view) -and $view.Current.WindowVisualState -eq 'Minimized') {
          $view.SetWindowVisualState([System.Windows.Automation.WindowVisualState]::Normal)
        }
        $selection.Select()
        [Console]::WriteLine([uint32]$handle)
        exit
      }
    }
  } catch {
    # A user may close the browser while its tabs are being enumerated.
  }
}
