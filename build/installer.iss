; 百里工作台（BailiDesk）Inno Setup 安装脚本
; CI 调用（在项目根目录）：iscc /DMyAppVersion=1.2.3 build\installer.iss
; 所有相对路径以本文件所在目录（build/）为基准。

#ifndef MyAppVersion
  #define MyAppVersion "0.0.0-dev"
#endif

#ifndef MyAppArch
  #define MyAppArch "amd64"
#endif

#define MyAppName "百里工作台"
#define MyAppExeName "BailiDesk.exe"
#define MyAppPublisher "百里觅码 (bailicode)"
#define MyAppURL "https://desk.bailicode.com"
#define MyAppRepoURL "https://github.com/bailicode/baili-desk"

[Setup]
AppId={{952195A1-D001-4EDC-9B88-5F6D88B0C9C0}
AppName={#MyAppName}
#if MyAppArch == "arm64"
ArchitecturesAllowed=arm64
ArchitecturesInstallIn64BitMode=arm64
#else
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
#endif
AppVersion={#MyAppVersion}
AppVerName={#MyAppName} {#MyAppVersion}
AppPublisher={#MyAppPublisher}
AppPublisherURL={#MyAppURL}
AppSupportURL={#MyAppRepoURL}/issues
AppUpdatesURL={#MyAppRepoURL}/releases
DefaultDirName={autopf}\BailiDesk
DisableProgramGroupPage=yes
CloseApplications=force
OutputDir=Output
OutputBaseFilename=BailiDesk-Setup-{#MyAppVersion}
SetupIconFile=windows\icon.ico
UninstallDisplayIcon={app}\{#MyAppExeName}
Compression=lzma2
SolidCompression=yes
WizardStyle=modern

[Languages]
Name: "en"; MessagesFile: "compiler:Default.isl"
Name: "zh"; MessagesFile: "compiler:Languages\ChineseSimplified.isl"

[Tasks]
Name: "desktopicon"; Description: "创建桌面快捷方式"; GroupDescription: "附加快捷方式:"

[InstallDelete]
Type: files; Name: "{app}\bailidesk.exe"

[Files]
Source: "bin\BailiDesk.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\LICENSE"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\NOTICE"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\DISCLAIMER.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\THIRD_PARTY_NOTICES.md"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"
Name: "{autodesktop}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; Tasks: desktopicon

[Registry]
; 卸载时清理应用在运行期写入的当前用户开机启动项，不改动安装阶段状态
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: none; ValueName: "BailiDesk"; Flags: dontcreatekey uninsdeletevalue
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run"; ValueType: none; ValueName: "BailiDesk"; Flags: dontcreatekey uninsdeletevalue
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: none; ValueName: "bailidesk"; Flags: dontcreatekey uninsdeletevalue
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run"; ValueType: none; ValueName: "bailidesk"; Flags: dontcreatekey uninsdeletevalue

[Run]
; 放行局域网子网入站（TCP/UDP），确保 DLNA 投屏时音箱能拉取本机音频流与 SSDP 响应
Filename: "{sys}\netsh.exe"; Parameters: "advfirewall firewall delete rule name=""bailidesk DLNA"""; Flags: runhidden
Filename: "{sys}\netsh.exe"; Parameters: "advfirewall firewall delete rule name=""BailiDesk DLNA"""; Flags: runhidden
Filename: "{sys}\netsh.exe"; Parameters: "advfirewall firewall add rule name=""BailiDesk DLNA"" dir=in action=allow program=""{app}\{#MyAppExeName}"" protocol=TCP remoteip=localsubnet profile=private enable=yes"; Flags: runhidden
Filename: "{sys}\netsh.exe"; Parameters: "advfirewall firewall add rule name=""BailiDesk DLNA"" dir=in action=allow program=""{app}\{#MyAppExeName}"" protocol=UDP remoteip=localsubnet profile=private enable=yes"; Flags: runhidden
Filename: "{app}\{#MyAppExeName}"; Description: "立即运行百里工作台"; Flags: nowait postinstall runascurrentuser

[UninstallRun]
Filename: "{sys}\netsh.exe"; Parameters: "advfirewall firewall delete rule name=""BailiDesk DLNA"""; Flags: runhidden; RunOnceId: "RemoveDLNAFirewallRule"
Filename: "{sys}\netsh.exe"; Parameters: "advfirewall firewall delete rule name=""bailidesk DLNA"""; Flags: runhidden; RunOnceId: "RemoveLegacyDLNAFirewallRule"
