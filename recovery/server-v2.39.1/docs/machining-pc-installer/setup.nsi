Target amd64-unicode
!include "MUI2.nsh"

!ifndef PAYLOAD
  !error "Set PAYLOAD to the verified PC 1.4.204 Windows executable."
!endif
!ifndef SETUP
  !error "Set SETUP to the output installer path."
!endif

!define APP "알파 가공 알림"
!define ALERT_EXE "AlphaMachiningPCAlerts-1.4.204.exe"
!define RUN_KEY "Software\Microsoft\Windows\CurrentVersion\Run"
!define UNINSTALL_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\AlphaMachiningPCAlerts"

Name "${APP}"
OutFile "${SETUP}"
RequestExecutionLevel user
InstallDir "$LOCALAPPDATA\AlphaMachiningPC\bin"
SetCompressor /SOLID lzma
SetDatablockOptimize on
SetDateSave off
VIProductVersion "1.4.204.0"
VIAddVersionKey "ProductName" "${APP}"
VIAddVersionKey "CompanyName" "Alpha"
VIAddVersionKey "FileDescription" "Alpha Machining PC Alerts Setup"
VIAddVersionKey "FileVersion" "1.4.204"
VIAddVersionKey "LegalCopyright" "Alpha"

!define MUI_WELCOMEPAGE_TITLE "${APP} 설치"
!define MUI_WELCOMEPAGE_TEXT "설치 후 가공 관리 권한이 있는 알파 계정으로 한 번 연결하세요.$\r$\n$\r$\n이후 Windows에 로그인할 때 가공 알림이 자동으로 시작됩니다."
!define MUI_FINISHPAGE_RUN_FUNCTION StartAlerts
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_TEXT "가공 알림 열기"
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "Korean"

Section "Install"
  SetShellVarContext current
  SetOutPath "$INSTDIR"
  IfFileExists "$INSTDIR\${ALERT_EXE}" installed
  ClearErrors
  File /oname=${ALERT_EXE} "${PAYLOAD}"
  IfErrors failed
installed:
  ClearErrors
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  IfErrors failed
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayName" "${APP}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayVersion" "1.4.204"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayIcon" "$INSTDIR\${ALERT_EXE}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoRepair" 1
  CreateShortcut "$SMPROGRAMS\${APP}.lnk" "$INSTDIR\${ALERT_EXE}" "-machining-alert-pc"
  IfErrors failed
  WriteRegStr HKCU "${RUN_KEY}" "AlphaMachiningPCAlerts" '"$INSTDIR\${ALERT_EXE}" -machining-alert-pc'
  IfErrors failed
  IfSilent 0 done
  Call StartAlerts
done:
  Goto exit
failed:
  SetErrorLevel 1
  Abort "가공 알림을 설치할 수 없습니다."
exit:
SectionEnd

Function StartAlerts
  FindWindow $0 "AlphaMachiningPCMain" ""
  IntCmp $0 0 launch
  ShowWindow $0 ${SW_RESTORE}
  System::Call 'user32::SetForegroundWindow(p r0)'
  Return
launch:
  Exec '"$INSTDIR\${ALERT_EXE}" -machining-alert-pc'
FunctionEnd

Section "Uninstall"
  SetShellVarContext current
  DeleteRegValue HKCU "${RUN_KEY}" "AlphaMachiningPCAlerts"
  FindWindow $0 "AlphaMachiningPCMain" ""
  IntCmp $0 0 remove
  ; 0x8002 is wmNativeStop in desktop_windows.go. Shut down the alert tray.
  SendMessage $0 0x8002 0 0 /TIMEOUT=1500
remove:
  Delete "$SMPROGRAMS\${APP}.lnk"
  DeleteRegKey HKCU "${UNINSTALL_KEY}"
  ; Preserve the DPAPI connection under Roaming AppData for future installs.
  Delete /REBOOTOK "$INSTDIR\${ALERT_EXE}"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir /REBOOTOK "$INSTDIR"
SectionEnd
