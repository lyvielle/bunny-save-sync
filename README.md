<p align="center">
  <img src="docs/banner.png" alt="Bunny Save Sync" width="100%">
</p>

<p align="center">
  A small desktop app for Windows and Linux that keeps a copy of your newest <a href="https://github.com/lyvielle/bunny-save"><b>Bunny Save</b></a> backups on your own PC.<br>
  It starts with your computer, sits in the tray and catches up on anything it missed while the PC was off.
</p>

<p align="center">
  <img src="docs/screenshots/app.png" alt="Bunny Save Sync window" width="80%">
</p>

---

## What it does

| | |
|---|---|
| **Copies your backups home** | Pulls the newest successful backups of the setups you pick from your Bunny Save server. |
| **Keeps the last few** | Keeps the last 5 backups per setup (you choose the number) and removes older ones. |
| **Catches up** | Checks at every start and then every 30 minutes, so a backup made at night is on your PC the next time you turn it on. |
| **Checks every download** | Each file is compared with the server's checksum before it counts as saved. A broken download never replaces a good file. |
| **Stays out of the way** | Starts at login, lives in the tray, and opens a small window only when you want it. |
| **Leaves encryption alone** | Encrypted backups stay encrypted on your PC, exactly as the server has them. |

<p align="center">
  <img src="docs/screenshots/backups.png" alt="Backups copied to this PC, one folder per setup" width="80%">
</p>

---

## Before you start

You need:

- **A running [Bunny Save](https://github.com/lyvielle/bunny-save) server.**
- **A direct way from your PC to that server**: the same network, or a VPN such as WireGuard, Tailscale, NetBird or
  ZeroTier. See [Reaching your server](#reaching-your-server).
- **Windows 10/11** or **Linux** (x86-64). On Linux, GTK 3 and WebKitGTK 4.1 (`webkit2gtk-4.1`), which most desktops already have.

## Install

Download from the [latest release](https://github.com/lyvielle/bunny-save-sync/releases/latest).

<table>
  <tr>
    <th width="50%">Windows</th>
    <th width="50%">Linux</th>
  </tr>
  <tr valign="top">
    <td>

Run **`BunnySaveSync-Setup.exe`**.

It installs for your user only (no admin rights needed), adds a Start menu entry and starts with Windows.
Uninstall it from *Settings → Apps*.

</td>
    <td>

Unpack **`bunny-save-sync-linux-amd64.tar.gz`** somewhere permanent and run it once:

```bash
mkdir -p ~/.local/opt
tar -xzf bunny-save-sync-linux-amd64.tar.gz -C ~/.local/opt
~/.local/opt/bunny-save-sync/bunny-save-sync
```

It adds itself to your app menu and to your desktop's startup list.

</td>
  </tr>
</table>

## First start

The window opens on its own the first time.

1. Enter your server's address, for example `http://homelab:8484` or `https://backup.example.com`, and click **Connect**.
2. Pick the setups you want, or leave **All setups** ticked to also get setups you add later.
3. Choose a download folder and how many backups to keep, then **Save**. The first sync starts right away.

After that, open it any time from the Start menu, the app menu or the tray icon. Closing the window doesn't stop syncing;
**Quit** in the tray (or the power button in the window) does, until the next login.

## Settings

Everything is set in the window. There are no files to edit.

| Setting | Default | What it does |
|---|---|---|
| **Bunny Save server** | empty | Address of your server. |
| **Download folder** | `Bunny Save Backups` in your home folder | Each setup gets its own subfolder. |
| **Keep last backups per setup** | `5` | How many of the newest backups are copied and kept. Older archives in the setup's folder are removed. |
| **Check every (minutes)** | `30` | How often it asks the server for new backups. It also checks at every start. |
| **Start at login** | on | Starts in the background when you log in. |
| **All setups / chosen setups** | all | Which setups to copy. |

<details>
<summary><b>Where things are stored</b></summary>

| | Windows | Linux |
|---|---|---|
| Settings | `%APPDATA%\bunny-save-sync\config.json` | `~/.config/bunny-save-sync/config.json` |
| Program | `%LOCALAPPDATA%\Programs\Bunny Save Sync` | wherever you unpacked it |
| Start at login | Startup apps (registry *Run* entry) | `~/.config/autostart/bunny-save-sync.desktop` |
| App menu entry | Start menu | `~/.local/share/applications/bunny-save-sync.desktop` |

The window is also available in any browser at `http://127.0.0.1:8485` while the app runs.
</details>

## Reaching your server

Bunny Save has no login of its own, so it should never be open to the internet. Bunny Save Sync needs to reach it the
same way you would:

- **At home**, on the same network: use the server's name or address, e.g. `http://homelab:8484` (Bunny Save must listen
  on that address, see its `BIND_ADDR` setting).
- **From anywhere, through a VPN** such as WireGuard, Tailscale, NetBird or ZeroTier: use the server's VPN name or address.
- **Through a reverse proxy with HTTPS** (Caddy, nginx, Traefik, ...): use its `https://` address. This works when the
  proxy only lets in trusted networks or VPN addresses. A login page in front of the server (basic auth, Authelia,
  Authentik and the like) blocks Bunny Save Sync, so keep the VPN or network rule as the gate instead.

## Restoring from a copy

Open the archive in Bunny Save with the upload icon in the sidebar (*Open an archive file*), then browse and restore as
usual. That works on the original server or on a fresh Bunny Save install, which is the point of having the copy.

## Good to know

- **Only the newest backups are copied.** With "keep 5", you always have the 5 most recent good backups of each setup.
- **Only backup archives are ever deleted** (`.tar.gz`, `.tar.zst`, `.tar.bz2`, `.zip`, and their `.gpg` / `.age` versions).
  Other files you put in the folders are left alone.
- **Lowering "keep"** removes the extra older archives at the next sync.
- **Two setups with the same name** share one folder and one keep count. Give them different names on the server.
- **No tray icon on GNOME?** Install the *AppIndicator and KStatusNotifierItem Support* extension. Everything also works
  from the app menu entry without it.
- **Windows without WebView2** (only very old Windows 10 builds) opens the page in your browser instead of a window.
- **The log** in the window shows the last 200 lines and starts fresh when the app restarts.
- **Its own page** listens on `127.0.0.1` only and refuses requests from other websites, so nothing outside your PC can change its settings.
