# NestNAS guide

Everything beyond the [README](../README.md): installing on each system, connecting devices, the network drive, external drives, smart search, security and known limitations.

- [Install](#install)
- [Connect a phone](#connect-a-phone)
- [Network drive (WebDAV)](#network-drive-webdav)
- [External drives](#external-drives)
- [Smart search and people](#smart-search-and-people)
- [Updates](#updates)
- [Forgotten password](#forgotten-password)
- [Ports](#ports)
- [Security design](#security-design)
- [Known limitations](#known-limitations)

## Install

### One line

```bash
curl -fsSL https://raw.githubusercontent.com/Saransh-Jainbu/nestnas/main/install.sh | sh      # Linux, macOS, Raspberry Pi
```
```powershell
irm https://raw.githubusercontent.com/Saransh-Jainbu/nestnas/main/install.ps1 | iex           # Windows
```

The installers pick the right file for your computer, check its SHA-256 checksum, and set NestNAS to start automatically.

### Download

Get the file for your device from the [latest release](https://github.com/Saransh-Jainbu/nestnas/releases/latest), then run `nestnas service install`.

| Your device | File |
|---|---|
| Windows PC (Intel or AMD) | `nestnas-windows-amd64.exe` |
| Windows on ARM (Snapdragon laptops) | `nestnas-windows-arm64.exe` |
| Mac with Apple silicon (M1 and later) | `nestnas-macos-arm64` |
| Mac with Intel | `nestnas-macos-amd64` |
| Linux PC or laptop | `nestnas-linux-amd64`, or the desktop app `nestnas_<version>_amd64.deb` |
| Raspberry Pi 3, 4, 5 (64-bit system), other ARM boards | `nestnas-linux-arm64` |
| Raspberry Pi with a 32-bit system, Pi Zero | `nestnas-linux-arm` |
| Android phone (the app, Android 10 or newer) | `NestNAS-android.apk`, see [Android app](#android-app) |

Linux builds are fully static and run on any distribution. Phones and tablets don't run NestNAS; they connect to it through the browser or the [Android app](#android-app).

### Build from source

Go 1.27 or newer:

```bash
git clone https://github.com/Saransh-Jainbu/nestnas.git
cd nestnas
make build
./nestnas service install
```

### Desktop app

**Linux:**

```bash
sudo apt install ./nestnas_*_amd64.deb
```

It shows the dashboard in its own window and attaches to the background service if one is running. It needs `libwebkit2gtk-4.0` (Ubuntu 22.04, Debian 12); on newer systems use the plain program and a browser.

**Windows:** there is no download yet; build it from source (needs [Go](https://go.dev/dl/), and the WebView2 runtime that ships with Windows 10 and 11):

```powershell
cd desktop
go build -tags production -ldflags "-s -w -H windowsgui" -o nestnas-desktop.exe .
```

The window keeps the dark look whatever the system theme, and is sharp on scaled displays.

### Autostart

```bash
nestnas service install      # run now and on every boot or login
nestnas service status
nestnas service uninstall    # removes autostart only; files and settings stay
```

It runs as your normal user, no root needed: a systemd user unit (Linux), a LaunchAgent (macOS) or Task Scheduler (Windows). On a laptop, closing the lid suspends it and takes the NAS offline; `service install` prints the setting that prevents that.

## Connect a phone

The quickest way: open **Connect & security** on the laptop and scan its two QR codes with the phone's camera, in order. They open the two addresses below.

1. On the phone, on the same Wi-Fi, open `http://<laptop-ip>:8081` in **Safari** (iPhone) or Chrome (Android) and install the certificate it offers. On iPhone, then turn it on under *Settings → General → About → Certificate Trust Settings*.
2. Open `https://<laptop-ip>:8443`, sign in, and choose **Add to Home Screen**.
3. Use the **Backup** tab to copy photos and videos to the NAS.

The certificate is a one-time step per device. NestNAS uses its own certificate authority, limited to private network addresses, so traffic on your Wi-Fi is encrypted. The **Connect & security** tab has the steps for every system and the fingerprint to compare.

### Android app

Prefer an app to the browser? Install [NestNAS-android.apk](https://github.com/Saransh-Jainbu/NestNAS/releases/latest/download/NestNAS-android.apk) from the latest release (Android 10 or newer; allow installing from your browser when Android asks). Open it, tap **Scan QR code** and scan the **Android app** code in **Connect & security**.

The app remembers your NAS and trusts its certificate by itself, so there's nothing to install in Android's settings. Uploads, downloads (saved to the Downloads folder) and the back button work as you'd expect. Like the browser, it needs the phone on the same network as the NAS. To switch to another NAS, scan that NAS's code.

### Open without warnings (optional)

By default each new device installs NestNAS's certificate once. To skip that, give NestNAS a free name from [DuckDNS](https://www.duckdns.org):

1. Sign in at duckdns.org (with Google, GitHub or another account it offers).
2. Type a name such as `myhome`, press **add domain**, and copy the token shown at the top of the page.
3. In **Connect & security → Open without warnings**, paste the name and token, then **Turn on**.

NestNAS points `myhome.duckdns.org` to the laptop's home-network address and gets a certificate from Let's Encrypt, which every phone and browser already trusts. Then open `https://myhome.duckdns.org:8443`: no warning, nothing to install, and the QR code uses this address. NestNAS renews the certificate and updates the address by itself. The IP addresses keep using NestNAS's own certificate. A few routers block names that point to a home address (DNS rebinding protection); on those networks, use the certificate steps above.

Away from home, use [Tailscale](https://tailscale.com) (free). The Connect & security tab walks you through it. Never port-forward NestNAS to the internet.

## Network drive (WebDAV)

Address: `https://<laptop-ip>:8443/dav/`, with your NestNAS username and password. Install the certificate first.

- **Mac:** Finder → Go → *Connect to Server* (⌘K).
- **Windows:** This PC → *Map network drive*. Windows refuses files over 50 MB by default: raise `FileSizeLimitInBytes` under `HKLM\SYSTEM\CurrentControlSet\Services\WebClient\Parameters` (for example to 4294967295) and restart the WebClient service, or use the web app for big files.
- **Linux:** Files → *Other Locations* → `davs://<laptop-ip>:8443/dav/`.
- **iPhone:** the Files app can't open WebDAV (only SMB). Use the web app, or a WebDAV app such as Documents by Readdle.

Deleting over WebDAV moves to the trash. Tested with the GNOME client; Finder and Windows follow their standard WebDAV support but haven't been tried on real machines.

## External drives

Pick the drive on the setup page (or later in **Settings → Storage location**). The picker shows free space and warns about limits: FAT32 can't hold files over 4 GB, and NTFS and exFAT don't keep Linux permissions.

Unplug and replug whenever you like:

- **Drive removed:** NestNAS pauses and says so. You can still sign in. It never falls back to the laptop's own disk, and it refuses a different drive at the same place.
- **Drive back:** it resumes by itself within seconds, even if the drive is mounted somewhere else this time.
- A file being uploaded at that moment fails and must be sent again.

**Moving the storage** (Settings → Storage location) copies only NestNAS's own data to the new folder, checks the copy, then switches over. The old copy is kept unless you tick "delete".

## Smart search and people

Optional, and off until an admin switches it on in the **Search** tab.

- **Photo search** finds photos by what they show: "beach at sunset", "birthday cake", "dog".
- **People** groups faces by person; name a group to find every photo of them. A photo with two people appears under both.

Everything runs inside NestNAS in pure Go, on your computer. The only network use is a one-time model download, checked against pinned SHA-256 checksums:

| Feature | Model | Size | Licence |
|---|---|---|---|
| Photo search | TinyCLIP (Standard or Small) | 337 MB / 94 MB | MIT |
| Finding faces | YuNet (OpenCV model zoo) | 0.2 MB | MIT |
| Telling people apart | SFace (OpenCV model zoo) | 39 MB | Apache-2.0 |

The first pass takes about a second per photo; after that only new photos are processed. Results are good, not perfect. Face data stays on your drive, and turning face recognition off deletes it.

## Appearance

**Settings → Appearance** lets each user switch between **Auto** (follows your device's light or dark setting), **Light**, and **Dark** themes.

## Updates

**Settings → About NestNAS → Check for updates** asks GitHub for the newest version; nothing is checked unless you press it. Admins can install the update in place: NestNAS downloads the file for this computer, checks it against the release's checksums, replaces itself and restarts. Everyone signs in again afterwards, and encrypted storage stays locked until unlocked unless auto-unlock is on. The desktop app and builds from source link to the release instead.

## Forgotten password

If you forget a user's password, stop NestNAS on the computer that stores its settings. For a manually started server, press **Ctrl+C** in its terminal. For an installed background service, run the stop command for your system:

```bash
# Linux (systemd user service)
systemctl --user stop nestnas.service

# macOS (LaunchAgent)
launchctl unload "$HOME/Library/LaunchAgents/io.nestnas.server.plist"
```

On Windows, stop the scheduled task from Command Prompt or PowerShell:

```powershell
schtasks /End /TN NestNAS
```

Once stopped, reset the password:

```bash
nestnas user reset-password admin
```

Replace `admin` with the account name. The command uses NestNAS's default settings folder; pass `--home "PATH"` if the server uses a custom one. It verifies the settings exist, then takes a lock shared with the server so a reset cannot be overwritten by stale in-memory settings. The command asks for the new password twice without displaying it. Passwords must be at least 8 characters. Start the service again after the reset:

```bash
# Linux (systemd user service)
systemctl --user start nestnas.service

# macOS (LaunchAgent)
launchctl load -w "$HOME/Library/LaunchAgents/io.nestnas.server.plist"
```

On Windows, start the scheduled task:

```powershell
schtasks /Run /TN NestNAS
```

## Ports

| Port | Reachable from | Serves |
|---|---|---|
| `8080` | this computer only | the dashboard over plain HTTP (never leaves the computer) |
| `8443` | your network | the dashboard, WebDAV and share links over HTTPS (TLS 1.3) |
| `8081` | your network | the device-setup page: only the public certificate |

## Security design

- **Passwords:** PBKDF2-HMAC-SHA256 (200k iterations), per-user salt, constant-time compare, rate-limited logins.
- **Sessions:** random 256-bit tokens in `HttpOnly; SameSite=Strict` cookies, and an origin check on every change.
- **Files:** every path is resolved inside the user's own folder, including through symlinks.
- **In transit:** TLS 1.3 only, with a private certificate authority name-constrained to private addresses, so even a leaked key can't impersonate a public website.
- **At rest:** AES-256-GCM in authenticated 64 KiB chunks, a key per file, master key wrapped by your passphrase (scrypt) and a recovery key. File names, sizes and dates are not hidden.
- **Updates:** only on request, verified against the release's `SHA256SUMS`.

The key-derivation code is checked against the official RFC test vectors and OpenSSL. See [SECURITY.md](../SECURITY.md) for the threat model and how to report a vulnerability.

## Known limitations

- **Early software:** no independent security audit yet, and the encryption format is NestNAS's own.
- **Tested on Ubuntu Linux and Windows 11.** On Windows the unit tests and the full end-to-end test (with and without encryption) pass, and the program and desktop window were run. Not yet tried there: autostart (Task Scheduler), the installer script, updating in place, and mapping the network drive in File Explorer. The macOS and Raspberry Pi builds are published but haven't been run on real machines; the same goes for Tailscale and iPhone and Mac clients.
- **Not a backup of the drive:** versions and snapshots live on the same drive. Keep a second copy of anything irreplaceable.
- **Encryption** protects a stolen or unplugged drive and your Wi-Fi traffic, not an unlocked NAS with malware on it. Lose both the passphrase and the recovery key and the files are gone by design.
- **Photos:** search and people read JPEG, PNG and GIF (not HEIC or WebP yet).
- **Phones:** iPhone Safari can't upload in the background, so keep the Backup page open.
- **Health:** most USB drives don't report temperature or SMART data; with `smartmontools` installed NestNAS can read them (usually needs root or administrator rights). Windows shows everything except the processor temperature, which Windows only gives to administrators. macOS shows fewer readings.
- Each new device needs the certificate once; sessions end when NestNAS restarts.
