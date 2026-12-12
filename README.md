> Disclaimer: Due to ongoing health issues I am no longer able to concentrate on developing software by myself. This project is therefore vibe-coded: written together with an AI assistant (Claude) and directed, tested and run by me. Read the code and the security notes below with that in mind.

# Bunny Save Sync

A small background tool for Windows and Linux that keeps a copy of your newest [Bunny Save](https://github.com/lyvielle/bunny-save)
backups on your own PC. It runs at login, sits in the tray, and pulls the most recent successful backups (the last 5 by default) of each setup you pick
from your Bunny Save server. If the PC was off when a backup was made, it is pulled the next time the tool starts.

It runs on your desktop or laptop, not on the server.

## Install

Download from the [latest release](https://github.com/lyvielle/bunny-save-sync/releases/latest):

* **Windows:** `BunnySaveSync-Setup.exe`. Installs for the current user only (no admin rights) into
  `%LOCALAPPDATA%\Programs\Bunny Save Sync`, adds a Start menu entry and starts at login. Uninstall from Windows Settings.
* **Linux:** `bunny-save-sync-linux-amd64.tar.gz`. Unpack it anywhere (e.g. `/opt/bunny-save-sync` or `~/.local/bin`) and run
  `bunny-save-sync` once. It adds an app-menu entry (`~/.local/share/applications`) and an autostart entry
  (`~/.config/autostart`), both pointing at where the binary is. Needs GTK 3 and WebKitGTK 4.1 (`webkit2gtk-4.1`, present
  on most desktops) and glibc 2.39 or newer.

On the first start the app window opens: enter the server address (e.g. `http://127.0.0.1:8484` or your
tailnet address), click **Connect**, choose setups and **Save**.

## Using it

* **App window:** start *Bunny Save Sync* from the Start menu / app menu or the tray icon. It is a native window
  (WebView2 on Windows, WebKitGTK on Linux) showing the control page. It starts the background service if that is not
  running yet; closing the window leaves the service running. The page is also at `http://127.0.0.1:8485` in any browser.
* **Tray menu:** Open, Sync now, Quit. On GNOME the tray icon needs the *AppIndicator and KStatusNotifierItem Support* extension;
  without it everything still works through the app window (which also has Sync now and Quit).
* **Settings:**

| Setting | Default | Meaning |
|---|---|---|
| Bunny Save server | empty | base URL of the server |
| Download folder | `~/Bunny Save Backups` | one subfolder per setup |
| Keep last backups per setup | 5 | how many of the newest backups per setup are pulled and kept; older archives in the folder are deleted |
| Check every (minutes) | 30 | how often the server is asked for new backups (also checked at every start) |
| Start at login | on | Windows: `HKCU\...\Run`; Linux: `~/.config/autostart/bunny-save-sync.desktop` |
| All setups / chosen setups | all | which server setups to mirror; "all" includes setups added later |

Settings are stored in `%APPDATA%\bunny-save-sync\config.json` (Windows) or `~/.config/bunny-save-sync/config.json` (Linux).

Command line: no flags opens the app window; `--background` runs the service (used by autostart and started by the window),
`--no-tray` (service without tray icon), `--port` (default 8485).

## How a sync works

1. `GET <server>/api/backups`, keep only backups with status `ok` of the chosen setups, take the newest *N* per setup (*N* = keep setting).
2. If a file is already in the setup folder with the same size, nothing is downloaded.
3. Otherwise `GET <server>/api/backups/<id>/download` into `<file>.part`, check size and SHA-256 against the server's
   record, then rename. The file's modification time is set to the backup's creation time.
4. Prune the setup folder to the newest *N* archives (by modification time). Only files with Bunny Save archive endings
   (`.tar.gz`, `.tar.zst`, `.tar.bz2`, `.zip`, plus `.gpg` / `.age`) are ever deleted; anything else in the folder is left alone.

After a failed check (e.g. the network is not up yet right after boot) it retries after 2 minutes instead of the full interval.
Archives are stored exactly as the server has them: encrypted backups stay encrypted and are restored with Bunny Save
("Open an archive file").

## Security notes

* The control page listens on `127.0.0.1` only and has no login, like Bunny Save itself. Requests from other host names are
  refused (DNS rebinding) and changes need a custom header, so other websites in your browser cannot change settings.
* Bunny Save has no authentication: anyone who can reach the server can download every backup. Only point this tool at a
  server on localhost or your tailnet, and prefer HTTPS when the connection leaves your machine.
* Downloads are checked against the SHA-256 the server reports. That proves the file arrived intact, not that the server is honest.

## Limitations

* Two server setups with the same name share one folder (and one retention count).
* The log in the control page is kept in memory (last 200 lines) and cleared on restart.
* Windows without the WebView2 runtime (only very old Windows 10 builds) opens the page in the default browser instead.
* Windows and Linux on x86-64 only.

## Development

```bash
go test ./...                     # sync logic against a fake server, local API guard
go run . --background --no-tray   # service, page on http://127.0.0.1:8485
go run .                          # app window (needs libgtk-3-dev and libwebkit2gtk-4.1-dev on Linux)
```

Layout: `main.go` (config, sync loop, local API, tray), `sync.go` (download, verification, retention), `autostart_*.go`
(per-OS autostart, app-menu entry, detached start, "open"), `window_*.go` (app window: GTK/WebKitGTK via cgo, WebView2), `web/` (control page, embedded into the binary), `installer/` (Inno Setup script).

Every push to `main` builds and publishes a release (`v1.0.<run number>`) with the Linux tarball and the Windows installer.
