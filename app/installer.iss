; Mirage Windows installer (Inno Setup 6)
;
; Packages the verified PyInstaller --onedir bundle (release-build\dist\Mirage)
; into a single clickable Setup.exe. Per-user install by default (no UAC needed);
; accounts, settings and pinned servers live under %LOCALAPPDATA%\Mirage so
; upgrades keep all user data intact.

#ifndef MyAppVersion
  #define MyAppVersion "0.0.0-dev"
#endif
#ifndef SourceDir
  #define SourceDir "..\release-build\dist\Mirage"
#endif
#ifndef OutputDir
  #define OutputDir "..\release-out"
#endif
#ifndef OutputBaseFilename
  #define OutputBaseFilename "Mirage-windows-x64-Setup"
#endif

[Setup]
AppId={{7B2E4D1F-9A63-4C5E-8B12-3D9F4A7C6E21}
AppName=Mirage
AppVersion={#MyAppVersion}
AppVerName=Mirage {#MyAppVersion}
AppPublisher=Mirage contributors
AppPublisherURL=https://github.com/siinsiw/mirage
AppSupportURL=https://github.com/siinsiw/mirage/releases
DefaultDirName={autopf}\Mirage
DefaultGroupName=Mirage
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
PrivilegesRequiredOverridesAllowed=dialog
ArchitecturesAllowed=x64
ArchitecturesInstallIn64BitMode=x64
Compression=lzma2/max
SolidCompression=yes
WizardStyle=modern
SetupIconFile=assets\app.ico
UninstallDisplayIcon={app}\Mirage.exe
OutputDir={#OutputDir}
OutputBaseFilename={#OutputBaseFilename}
CloseApplications=yes
RestartApplications=no

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"

[Files]
Source: "{#SourceDir}\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs

[Icons]
Name: "{autoprograms}\Mirage"; Filename: "{app}\Mirage.exe"
Name: "{autodesktop}\Mirage"; Filename: "{app}\Mirage.exe"; Tasks: desktopicon

[Run]
Filename: "{app}\Mirage.exe"; Description: "{cm:LaunchProgram,Mirage}"; Flags: nowait postinstall skipifsilent
