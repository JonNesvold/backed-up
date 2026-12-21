<h1>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/backed-up-banner-dark.png">
    <img src="assets/backed-up-banner-light.png" width="598" alt="Backed Up — the Go gopher in a NixOS headband, on the toilet with a GrapheneOS phone">
  </picture>
</h1>

Make a GrapheneOS phone reproducible. `backed-up` captures your apps, permissions and settings over adb into `spec.json`, then applies that spec to a fresh install.

## Requirements

| For | Needs |
|---|---|
| Building | Go 1.27+ |
| `capture`, `apply` | `adb` (Android platform-tools), Linux or macOS |
| `watch` | Linux, `notify-send` (libnotify), a notification server that supports the default action and keeps `critical` notifications on screen |
| The phone | GrapheneOS (other Android should work, untested) with USB debugging on |

NixOS is optional — see [NixOS](#nixos).

## Getting started

### 1. Prepare the phone

1. **Settings › About phone** → tap **Build number** 7 times.
2. **Settings › System › Developer options** → turn on **USB debugging**.
3. Plug in, unlock, tap **Allow** on the USB debugging prompt (tick **Always allow from this computer**).
4. `adb devices` must show your phone as `device`. `unauthorized` means the prompt was not accepted.

Turn USB debugging off when you are not using backed-up.

### 2. Build

```
go build -o bin/backed-up ./cmd/backed-up
```

### 3. Check `watch` will work (Linux)

```
notify-send --urgency=critical --action=default="Run backup" --wait "backed-up" "Click to run backup"
```

The notification must stay on screen, and clicking it must print `default`.

## NixOS

Try it without installing:

```
nix run github:JonNesvold/backed-up -- capture
```

Install with `watch` as a systemd user service. In your `flake.nix`:

```nix
inputs.backed-up.url = "github:JonNesvold/backed-up";
```

In your NixOS configuration:

```nix
imports = [ inputs.backed-up.nixosModules.default ];
services.backed-up.enable = true;
```

| Option | Default | Meaning |
|---|---|---|
| `services.backed-up.enable` | `false` | run `backed-up watch` as a systemd user service in the graphical session |
| `services.backed-up.dir` | `%h/backed-up/backup` | where backups go; `%h` is your home directory |
| `services.backed-up.package` | this flake's package | the package to run |

The service never restarts on its own; if it stops, it stays stopped until the next login.

## Usage

Connect the phone and check `adb devices` shows `device`.

```
./bin/backed-up capture   # phone → backup/spec.json + backup/apks/
./bin/backed-up apply     # backup/ → phone
```

`apply` on a phone that already matches the spec changes nothing.

### Watch

```
./bin/backed-up watch
```

Waits for the phone over USB. When it connects, a critical notification asks to run a backup; clicking it runs `capture`, and a second notification reports done or failed. Dismissing it skips the backup. It then waits for the phone to be unplugged and starts over. Meant to run as a systemd user service.

A failed backup is reported and watching goes on. A failure of adb or notify-send stops `watch`; nothing is retried.

## What it captures

| Item | How |
|---|---|
| Third-party apps | `pm list packages -3`; base and split APKs pulled with `adb pull` |
| Runtime permissions | granted entries under `runtime permissions:` in `dumpsys package` |
| Disabled packages | `pm list packages -d` |
| Settings | `dumpsys settings`, user 0, global/secure/system |

### How settings are chosen

Android records which package last set each setting. `backed-up` keeps only settings last set by user-facing packages (`BACKED_UP_SETTERS`), so system-managed state is left out. Unset values (`null`) and keys in `BACKED_UP_SKIP_KEYS` are dropped.

## What it does not capture

- App data — use Seedvault
- Saved Wi-Fi passwords
- Accounts and sign-ins
- GrapheneOS per-app Network and Sensors toggles — not verified

## Apply order

1. Install missing apps (`adb install-multiple`)
2. Grant runtime permissions (`pm grant`)
3. Disable packages (`pm disable-user --user 0`)
4. Write settings that differ from the phone (`settings put`)

It stops at the first failure. Nothing is retried.

## Configuration

Defaults are built in; environment variables override them.

| Variable | Default | Meaning |
|---|---|---|
| `BACKED_UP_ADB` | `adb` | adb binary |
| `BACKED_UP_SERIAL` | empty | device serial for `adb -s`; empty uses the single connected device |
| `BACKED_UP_DIR` | `backup` | where `spec.json` and APKs live |
| `BACKED_UP_NOTIFY` | `notify-send` | notify-send binary, used by `watch` |
| `BACKED_UP_SETTERS` | `com.android.settings,com.android.systemui,com.android.launcher3,com.android.nfc` | capture settings last set by these packages |
| `BACKED_UP_SKIP_KEYS` | see `internal/config/config.go` | device-bound or security-sensitive keys never captured or applied |

## Privacy

`backup/` holds your installed apps and settings. It is in `.gitignore`. Keep it private.

## Layout

```
flake.nix          package and NixOS module
nix/               package.nix, module.nix
cmd/backed-up/     CLI wiring: capture, apply, watch
internal/config/   environment config (cleanenv)
internal/core/     pure shared functions — parsing, filtering, diffing, argument building
internal/command/  the only code that runs external programs
internal/adb/      the only code that talks to the phone
internal/notify/   desktop notifications via notify-send
internal/spec/     spec.json types, read/write
```

## Test

```
go vet ./... && go test ./...
```

## Credits

The Go gopher was designed by Renée French and is licensed under CC BY 4.0.
