> Disclaimer: Due to ongoing health issues I am no longer able to concentrate on developing software by myself. This project is therefore vibe-coded: written together with an AI assistant (Claude) and directed, tested and run by me. Read the code and the security notes below with that in mind.

# Bunny Save Sync

A small background tool for Windows and Linux that keeps a copy of your newest [Bunny Save](https://github.com/lyvielle/bunny-save)
backups on your own PC. It runs at login, sits in the tray, and pulls the most recent successful backup of each setup you pick
from your Bunny Save server. If the PC was off when a backup was made, it is pulled the next time the tool starts.

It runs on your desktop or laptop, not on the server.

## Install

Download from the [latest release](https://github.com/lyvielle/bunny-save-sync/releases/latest):

* **Windows:** `BunnySaveSync-Setup.exe`. Installs for the current user only (no admin rights) into
  `%LOCALAPPDATA%\Programs\Bunny Save Sync`, adds a Start menu entry and starts at login. Uninstall from Windows Settings.
* **Linux:** `bunny-save-sync-linux-amd64.tar.gz`. Unpack it anywhere (e.g. `~/.local/bin`) and run `bunny-save-sync` once.
  It adds itself to `~/.config/autostart` so it starts with your desktop session.

On the first start the control page opens in your browser: enter the server address (e.g. `http://127.0.0.1:8484` or your
tailnet address), click **Connect**, choose setups and **Save**.

## Using it

* **Control page:** `http://127.0.0.1:8485`. Open it from the tray icon, or start the program again (a second start only opens
  the page of the one already running).
* **Tray menu:** Open, Sync now, Quit. On GNOME the tray icon needs the *AppIndicator and KStatusNotifierItem Support* extension;
  without it everything still works through the control page (which also has Sync now and Quit).
* **Settings:**

| Setting | Default | Meaning |
|---|---|---|
| Bunny Save server | empty | base URL of the server |
| Download folder | `~/Bunny Save Backups` | one subfolder per setup |
| Keep last backups per setup | 5 | older archives in a setup folder are deleted after a new one arrives |
| Check every (minutes) | 30 | how often the server is asked for new backups (also checked at every start) |
| Start at login | on | Windows: `HKCU\...\Run`; Linux: `~/.config/autostart/bunny-save-sync.desktop` |
| All setups / chosen setups | all | which server setups to mirror; "all" includes setups added later |

Settings are stored in `%APPDATA%\bunny-save-sync\config.json` (Windows) or `~/.config/bunny-save-sync/config.json` (Linux).

Command line flags: `--background` (do not open the page, used by autostart), `--no-tray`, `--port` (default 8485).

## How a sync works

1. `GET <server>/api/backups`, keep only backups with status `ok` of the chosen setups, take the newest per setup.
2. If that file is already in the setup folder with the same size, nothing is downloaded.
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

* Only the newest backup per setup is pulled. Backups made and superseded while the PC was off are skipped.
* Two server setups with the same name share one folder (and one retention count).
* The log in the control page is kept in memory (last 200 lines) and cleared on restart.
* Linux has no app-menu entry; start the binary again or open `http://127.0.0.1:8485`.
* Windows and Linux on x86-64 only.

## Development

```bash
go test ./...                     # sync logic against a fake server, local API guard
go run . --no-tray                # control page on http://127.0.0.1:8485
```

Layout: `main.go` (config, sync loop, local API, tray), `sync.go` (download, verification, retention), `autostart_*.go`
(per-OS autostart and "open"), `web/` (control page, embedded into the binary), `installer/` (Inno Setup script).

Every push to `main` builds and publishes a release (`v1.0.<run number>`) with the Linux tarball and the Windows installer.
