Target amd64-unicode
!include "MUI2.nsh"

!ifndef PAYLOAD
  !error "Set PAYLOAD to the verified Windows executable."
!endif
!ifndef SETUP
  !error "Set SETUP to the output installer path."
!endif

!define APP "알파 가공 알림"
!define APP_VERSION "1.4.211"
!ifdef WIN7
  !define ALERT_EXE "AlphaMachiningPCAlerts-Win7-${APP_VERSION}.exe"
!else
  !define ALERT_EXE "AlphaMachiningPCAlerts-${APP_VERSION}.exe"
!endif
!define RUN_KEY "Software\Microsoft\Windows\CurrentVersion\Run"
!define UNINSTALL_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\AlphaMachiningPCAlerts"

Name "${APP}"
OutFile "${SETUP}"
RequestExecutionLevel user
InstallDir "$LOCALAPPDATA\AlphaMachiningPC\bin"
SetCompressor /SOLID lzma
SetDatablockOptimize on
SetDateSave off
VIProductVersion "${APP_VERSION}.0"
VIAddVersionKey "ProductName" "${APP}"
VIAddVersionKey "CompanyName" "Alpha"
VIAddVersionKey "FileDescription" "Alpha Machining PC Alerts Setup"
VIAddVersionKey "FileVersion" "${APP_VERSION}"
VIAddVersionKey "LegalCopyright" "Alpha"

!ifdef WIN7
  !define MUI_WELCOMEPAGE_TITLE "${APP} 설치 · Windows 7 64비트"
!else
  !define MUI_WELCOMEPAGE_TITLE "${APP} 설치"
!endif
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
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayVersion" "${APP_VERSION}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayIcon" "$INSTDIR\${ALERT_EXE}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoRepair" 1
  CreateShortcut "$SMPROGRAMS\${APP}.lnk" "$INSTDIR\${ALERT_EXE}" "-machining-alert-pc"
  IfErrors failed
  WriteRegStr HKCU "${RUN_KEY}" "AlphaMachiningPCAlerts" '"$INSTDIR\${ALERT_EXE}" -machining-alert-pc'
  IfErrors failed
  IfFileExists "$INSTDIR\AlphaMachiningPCAlerts-1.4.204.exe" stop_legacy
  IfFileExists "$INSTDIR\AlphaMachiningPCAlerts-Win7-1.4.206.exe" stop_legacy
  IfFileExists "$INSTDIR\AlphaMachiningPCAlerts-Win7-1.4.207.exe" stop_legacy legacy_updated
stop_legacy:
  FindWindow $0 "AlphaMachiningPCMain" ""
  IntCmp $0 0 delete_legacy
  SendMessage $0 0x8002 0 0 /TIMEOUT=1500
delete_legacy:
  StrCpy $1 15
retry_legacy:
  Delete "$INSTDIR\AlphaMachiningPCAlerts-1.4.204.exe"
  Delete "$INSTDIR\AlphaMachiningPCAlerts-Win7-1.4.206.exe"
  Delete "$INSTDIR\AlphaMachiningPCAlerts-Win7-1.4.207.exe"
  IfFileExists "$INSTDIR\AlphaMachiningPCAlerts-1.4.204.exe" wait_legacy
  IfFileExists "$INSTDIR\AlphaMachiningPCAlerts-Win7-1.4.206.exe" wait_legacy
  IfFileExists "$INSTDIR\AlphaMachiningPCAlerts-Win7-1.4.207.exe" wait_legacy legacy_updated
wait_legacy:
  IntOp $1 $1 - 1
  IntCmp $1 0 legacy_updated
  Sleep 200
  Goto retry_legacy
legacy_updated:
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
!ifdef WIN7
  ; The UI thread can close before Windows releases the running EXE.
  StrCpy $1 15
retry_delete:
  Delete "$INSTDIR\${ALERT_EXE}"
  IfFileExists "$INSTDIR\${ALERT_EXE}" 0 removed
  IntOp $1 $1 - 1
  IntCmp $1 0 fallback
  Sleep 200
  Goto retry_delete
fallback:
!endif
  Delete /REBOOTOK "$INSTDIR\${ALERT_EXE}"
!ifdef WIN7
removed:
!endif
  Delete "$INSTDIR\Uninstall.exe"
  RMDir /REBOOTOK "$INSTDIR"
SectionEnd
