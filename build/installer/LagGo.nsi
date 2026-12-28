Unicode true
!include MUI2.nsh
!include x64.nsh
!include FileFunc.nsh

Name "LagGo"
OutFile "..\bin\LagGo-Setup-${VERSION}.exe"
InstallDir "$LOCALAPPDATA\Programs\LagGo"
InstallDirRegKey HKCU "Software\iscud\LagGo" "InstallDir"
RequestExecutionLevel user
SetCompressor /SOLID lzma
ManifestDPIAware true

VIProductVersion "${VERSION}.0"
VIAddVersionKey "ProductName" "LagGo"
VIAddVersionKey "CompanyName" "iscud"
VIAddVersionKey "FileDescription" "LagGo Setup"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "LegalCopyright" "Copyright © 2026 iscud"

!define MUI_ICON "..\icon.ico"
!define MUI_UNICON "..\icon.ico"
!define MUI_ABORTWARNING
!define MUI_FINISHPAGE_RUN "$INSTDIR\LagGo.exe"
!define UNKEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\LagGo"

!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "Arabic"

LangString Running ${LANG_ENGLISH} "Quit LagGo from the icon beside the clock, then choose Retry."
LangString Running ${LANG_ARABIC} "أنهِ LagGo من الأيقونة بجانب الساعة ثم اختر إعادة المحاولة."
LangString RemoveData ${LANG_ENGLISH} "Also remove the settings of LagGo and its days?"
LangString RemoveData ${LANG_ARABIC} "هل تريد أيضاً حذف إعدادات LagGo والأيام المحفوظة؟"
LangString Need64 ${LANG_ENGLISH} "LagGo needs 64-bit Windows."
LangString Need64 ${LANG_ARABIC} "يحتاج LagGo إلى Windows بنواة 64 بت."

Function .onInit
  ${IfNot} ${RunningX64}
    MessageBox MB_ICONSTOP "$(Need64)" /SD IDOK
    Abort
  ${EndIf}
FunctionEnd

Function Relaunch
  ${GetParameters} $2
  ClearErrors
  ${GetOptions} $2 "/RELAUNCH" $3
  IfErrors stay
  Exec '"$INSTDIR\LagGo.exe" --background'
  stay:
FunctionEnd

Section
  SetOutPath "$INSTDIR"
  System::Call 'kernel32::OpenEventW(i 2, i 0, w "Local\LagGoLeave") p .r0'
  ${If} $0 P<> 0
    System::Call 'kernel32::SetEvent(p r0)'
    System::Call 'kernel32::CloseHandle(p r0)'
    Sleep 3000
  ${EndIf}
  retry:
  ClearErrors
  SetOverwrite try
  StrCpy $1 0
  silent:
  ClearErrors
  File "..\bin\LagGo.exe"
  IfErrors 0 copied
  ${If} ${Silent}
  ${AndIf} $1 < 12
    IntOp $1 $1 + 1
    Sleep 1000
    Goto silent
  ${EndIf}
  MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "$(Running)" /SD IDCANCEL IDRETRY retry
  Call Relaunch
  Abort
  copied:
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateShortcut "$SMPROGRAMS\LagGo.lnk" "$INSTDIR\LagGo.exe"
  CreateShortcut "$DESKTOP\LagGo.lnk" "$INSTDIR\LagGo.exe"
  WriteRegStr HKCU "Software\iscud\LagGo" "InstallDir" "$INSTDIR"
  WriteRegStr HKCU "${UNKEY}" "DisplayName" "LagGo"
  WriteRegStr HKCU "${UNKEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNKEY}" "Publisher" "iscud"
  WriteRegStr HKCU "${UNKEY}" "DisplayIcon" "$INSTDIR\LagGo.exe"
  WriteRegStr HKCU "${UNKEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNKEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegStr HKCU "${UNKEY}" "QuietUninstallString" '"$INSTDIR\Uninstall.exe" /S'
  WriteRegDWORD HKCU "${UNKEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNKEY}" "NoRepair" 1
  Call Relaunch
SectionEnd

Section Uninstall
  again:
  ClearErrors
  Delete "$INSTDIR\LagGo.exe"
  IfErrors 0 removed
  MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "$(Running)" /SD IDCANCEL IDRETRY again
  Abort
  removed:
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\LagGo.lnk"
  Delete "$DESKTOP\LagGo.lnk"
  DeleteRegValue HKCU "Software\Microsoft\Windows\CurrentVersion\Run" "LagGo"
  DeleteRegKey HKCU "${UNKEY}"
  DeleteRegKey HKCU "Software\iscud\LagGo"
  MessageBox MB_YESNO|MB_ICONQUESTION|MB_DEFBUTTON2 "$(RemoveData)" /SD IDNO IDNO done
  Delete "$LOCALAPPDATA\LagGo\settings.json"
  Delete "$LOCALAPPDATA\LagGo\games.json"
  Delete "$LOCALAPPDATA\LagGo\changes.json"
  Delete "$LOCALAPPDATA\LagGo\servers.json"
  Delete "$LOCALAPPDATA\LagGo\snail.json"
  nsExec::Exec '"$SYSDIR\cmd.exe" /d /c rmdir /s /q "$LOCALAPPDATA\LagGo\updates"'
  Pop $0
  Delete "$LOCALAPPDATA\LagGo\running.json"
  Delete "$LOCALAPPDATA\LagGo\days\*.json"
  Delete "$LOCALAPPDATA\LagGo\days\*.new"
  RMDir "$LOCALAPPDATA\LagGo\days"
  nsExec::Exec '"$SYSDIR\cmd.exe" /d /c rmdir /s /q "$LOCALAPPDATA\LagGo\webview"'
  Pop $0
  RMDir "$LOCALAPPDATA\LagGo"
  done:
SectionEnd
