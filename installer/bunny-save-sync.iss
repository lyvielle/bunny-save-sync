; Minimal per-user installer (no admin rights). Built by CI: iscc /DAppVersion=x.y.z installer\bunny-save-sync.iss
#ifndef AppVersion
  #define AppVersion "0.0.0"
#endif

[Setup]
AppId={{6F1C2B7E-3D4A-4E59-9B1F-B5A7C0D2E8F1}
AppName=Bunny Save Sync
AppVersion={#AppVersion}
AppPublisher=lyvielle
AppPublisherURL=https://github.com/lyvielle/bunny-save-sync
DefaultDirName={localappdata}\Programs\Bunny Save Sync
DefaultGroupName=Bunny Save Sync
DisableProgramGroupPage=yes
DisableDirPage=yes
PrivilegesRequired=lowest
OutputDir=..\dist
OutputBaseFilename=BunnySaveSync-Setup
SetupIconFile=..\web\favicon.ico
UninstallDisplayIcon={app}\bunny-save-sync.exe
Compression=lzma2
SolidCompression=yes
WizardStyle=modern

[Files]
Source: "..\dist\bunny-save-sync.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\web\favicon.ico"; DestDir: "{app}"; DestName: "bunny-save-sync.ico"

[Icons]
Name: "{userprograms}\Bunny Save Sync"; Filename: "{app}\bunny-save-sync.exe"; IconFilename: "{app}\bunny-save-sync.ico"

; Autostart: the app itself keeps this value in sync with its "Start at login" setting; uninstall removes it.
[Registry]
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: string; ValueName: "BunnySaveSync"; ValueData: """{app}\bunny-save-sync.exe"" --background"; Flags: uninsdeletevalue

[Run]
Filename: "{app}\bunny-save-sync.exe"; Description: "Start Bunny Save Sync"; Flags: nowait postinstall

[UninstallRun]
Filename: "{sys}\taskkill.exe"; Parameters: "/F /IM bunny-save-sync.exe"; Flags: runhidden; RunOnceId: "StopApp"

[Code]
// Stop a running copy before files are replaced (a tray app has no window for Restart Manager to close).
function PrepareToInstall(var NeedsRestart: Boolean): String;
var Code: Integer;
begin
  Exec(ExpandConstant('{sys}\taskkill.exe'), '/F /IM bunny-save-sync.exe', '', SW_HIDE, ewWaitUntilTerminated, Code);
  Result := '';
end;
