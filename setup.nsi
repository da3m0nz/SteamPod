Unicode true
Name "SteamPod"
OutFile "dist/SteamPod-Setup.exe"
InstallDir "$LOCALAPPDATA\SteamPod"
RequestExecutionLevel user
Page directory
Page instfiles
Section
SetOutPath "$INSTDIR"
File "SteamPod.exe"
File "OFL.txt"
WriteUninstaller "$INSTDIR\Uninstall.exe"
CreateShortcut "$DESKTOP\SteamPod.lnk" "$INSTDIR\SteamPod.exe"
CreateShortcut "$SMPROGRAMS\Uninstall SteamPod.lnk" "$INSTDIR\Uninstall.exe"
SectionEnd
Section Uninstall
Delete "$DESKTOP\SteamPod.lnk"
Delete "$SMPROGRAMS\Uninstall SteamPod.lnk"
Delete "$INSTDIR\SteamPod.exe"
Delete "$INSTDIR\OFL.txt"
Delete "$INSTDIR\Uninstall.exe"
RMDir "$INSTDIR"
SectionEnd
