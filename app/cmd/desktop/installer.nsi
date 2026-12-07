Unicode true
Name "Linkwy"
OutFile "../../build/linkwy-setup-windows-amd64.exe"
InstallDir "$LOCALAPPDATA\Programs\Linkwy"
RequestExecutionLevel user
!include LogicLib.nsh
Page instfiles
UninstPage instfiles

Section "Linkwy"
  SetRegView 32
  ReadRegStr $0 HKLM "Software\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}" "pv"
  ${If} $0 == ""
  ${OrIf} $0 == "0.0.0.0"
    ReadRegStr $0 HKCU "Software\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}" "pv"
    ${If} $0 == ""
    ${OrIf} $0 == "0.0.0.0"
      InitPluginsDir
      SetOutPath "$PLUGINSDIR"
      File "webview2.ps1"
      nsExec::ExecToLog '"$SYSDIR\WindowsPowerShell\v1.0\powershell.exe" -NoProfile -NonInteractive -ExecutionPolicy Bypass -File "$PLUGINSDIR\webview2.ps1"'
      Pop $0
      ${If} $0 != 0
        MessageBox MB_OK|MB_ICONSTOP "Linkwy needs Microsoft Edge WebView2. Connect to the internet or install the official runtime, then try again." /SD IDOK
        SetErrorLevel 1
        Abort
      ${EndIf}
    ${EndIf}
  ${EndIf}
  SetOutPath "$INSTDIR"
  File /oname=Linkwy.exe "../../build/linkwy-desktop-windows-amd64.exe"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateShortcut "$SMPROGRAMS\Linkwy.lnk" "$INSTDIR\Linkwy.exe"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Linkwy" "DisplayName" "Linkwy"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Linkwy" "UninstallString" '"$INSTDIR\Uninstall.exe"'
SectionEnd

Section "Uninstall"
  Delete "$SMPROGRAMS\Linkwy.lnk"
  Delete "$INSTDIR\Linkwy.exe"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Linkwy"
  DeleteRegValue HKCU "Software\Microsoft\Windows\CurrentVersion\Run" "Linkwy"
SectionEnd
