# PC guide

`3dssavesync` is one program, with nothing else to install. On Windows, it opens no console window during your games. It syncs the saves before the game, starts the emulator, waits until it closes, then syncs again.

## The settings page

Double-click the program, or the **3dssavesync** shortcut. A settings page opens: on Windows in a window of its own (Edge in app mode, without tabs or address bar), elsewhere in your browser. It opens on **Games**. Its address is local (`http://127.0.0.1:<port>/<secret>/`): only this PC can open it.

![Settings page](images/settings-en.png)

**First start** (no settings yet): the page walks you through 4 numbered steps, with **Previous** and **Next**: 1 **Server** (with **Test the connection**), 2 **Emulators and frontends** (**Save and continue** writes the settings, like **Save**), 3 **3DS SD card** (**Skip** if you have no card reader), 4 **Everything is ready**. Then **Finish** shows the normal page.

At the top, four badges show the state at a glance: server reachable or not, emulators ready, games on the server, and **Checks** ("All good" or "2 to do"). Click one to open its part. The menu on the left opens one part at a time; a number next to a part counts the lines of **Checks** left to do there. **Close settings**, at the bottom of the menu, stops the settings program. The parts:

1. **Server**: **On this PC (advised)**, the default, or **On my own server (advanced)** (address and access code, button **Test the connection**). See the [server guide](guide-server.md).
2. **3DS SD card** (after the server is saved): put the 3DS SD card in the PC and click **Pair the 3DS**. The address and access code go into `3ds/3dssavesync/config.ini` on the card. The old file is copied first, and its other settings are kept. The page also copies `cias/3dssavesync.cia`, of the same version as the PC program (an older different file is copied first, with the date in its name). On the 3DS, open FBI, then **SD** > **cias** > **3dssavesync.cia** > **Install and delete CIA**. The page warns when FBI is not on the card ([FBI](https://github.com/nh-server/FBI-NH/releases/latest)). No card reader? Copy [3dssavesync.cia](https://github.com/programgames/3dssavesync/releases/latest/download/3dssavesync.cia) to the 3DS by FTP and install it with FBI. Then open **No SD card reader?**, click **Download config.ini** and copy it by FTP to `sdmc:/3ds/3dssavesync/`, or press **SELECT** in the 3DS app and enter the **Server** and **Access code** that the page shows.
3. **Program**: copies the program to a fixed place, so that frontends and shortcuts always find it: `%LOCALAPPDATA%\Programs\3dssavesync` (Windows), `~/.local/bin` (Linux), `~/Applications/3dssavesync` (macOS). Portable version: this part is hidden, the program stays where it is.
4. **Emulators**: one line per emulator of your settings, with a switch, its consoles, its state (**Ready**, **To check** with the same reason as in **Checks**, or **Not used**), **Open** (starts it without a game, with a sync before and after) and **Configure** (its save and ROM folders). Emulators found on the PC but not in your settings (PATH, usual folders, Flatpak, EmuDeck AppImages, `/Applications`, LaunchBox emulators) are off, under **Other emulators found on this PC**: turn on the ones to sync. **Add an emulator by hand** adds another one.
5. **Starting games**: LaunchBox (Windows), ES-DE, **Set up LaunchBox and ES-DE**, one shortcut per emulator that has a ROM folder (**3dssavesync &lt;emulator&gt;**), the **3dssavesync** shortcut, and **Show the icon near the clock** (see [The icon near the clock](#the-icon-near-the-clock)).
6. **Games**: all your games on the server, by console, with a search and a sort by name or last save; Pokémon games also show their play time and trainer. Pick one to get back an old version of its save (see [Restore an old version](#restore-an-old-version)). **Sync all** syncs the games of every closed emulator without starting one: handy after playing outside your frontend, or to upload all your saves the first time. An open emulator is skipped, and a game in conflict is left as it is until you start it (it then asks which version to keep). The icon near the clock has the same **Sync all** item.
7. **ROM hacks**: give a hack its own save (see [ROM hacks](#rom-hacks)).
8. **Uninstall** (red box at the bottom of **Starting games**): gives LaunchBox and ES-DE their original emulators back, then moves the shortcuts and the program to the Recycle Bin (portable version: the program and its folder stay). See [ADR 0019](adr/0019-desinstallation.md).
9. **Checks** ("Is everything ready?"): the lines left to do come first, each with a button that opens the right part; the good ones are folded under "N checks are fine". The server answers and accepts the access code; each save folder of your emulators exists; LaunchBox has the "(3dssavesync)" emulator as default; ES-DE is set up; the 3DS SD card was prepared from this PC (date of the last success); the icon near the clock runs; a new version is out. Nothing is changed. **Check again** reads everything again.

The **Save** bar shows only on **Server**, **Emulators** and **Starting games**: the settings of these parts apply when you click **Save**. The buttons that do one thing (**Pair the 3DS**, **Set up LaunchBox and ES-DE**, **Restore this version**, **Add** a ROM hack, **Update**, **Uninstall 3dssavesync**) act at once. A personal server that isn't responding blocks the save. Every file that changes (`config.json`, frontend files) is copied first, with the date in its name. The access code is never shown, except the address and access code of the local server, in the box "Enter these on the 3DS". The program stops when you click **Close settings**, or 2 minutes after you close the tab.

**Set up the phone** (on **Server**, after the server is saved): **Show the QR code** shows a QR code with the saved address and access code (for the local server, the same network address as for the 3DS). In the Android app, tap **Scan the PC's QR code** in **Settings**: see the [Android guide](guide-android.md). The QR code holds your access code: keep it private, and click **Hide** when the phone is set up.

No browser (SSH, Steam Deck in Game mode): `3dssavesync setup --no-browser` prints the address of the page, and `3dssavesync setup --text` asks the same questions in the terminal.

**Set up LaunchBox and ES-DE**: after a frontend update or reset (EmuDeck rewrites the ES-DE files), close the frontend, open **3dssavesync** and click **Set up LaunchBox and ES-DE**. What is already in place does not change. Same in a terminal: `3dssavesync repair`.

Frontends to set up by hand (Steam ROM Manager, EmuDeck, RetroDECK, Playnite, RetroBat, Pegasus, Lutris, Attract-Mode): [frontend guide](guide-frontends.md).

## Portable version

Keep everything in one folder, for example `LaunchBox\ThirdParty\3dssavesync`, a USB drive or the SD card of a Steam Deck:

1. Download [3dssavesync-windows-amd64-portable.zip](https://github.com/programgames/3dssavesync/releases/latest/download/3dssavesync-windows-amd64-portable.zip) or [3dssavesync-linux-amd64-portable.tar.gz](https://github.com/programgames/3dssavesync/releases/latest/download/3dssavesync-linux-amd64-portable.tar.gz).
2. Extract it to a folder where you can write (not `Program Files`, not a read-only drive).
3. Start `3dssavesync` from this folder (Linux: `./3dssavesync setup`), then follow the settings page as in the [Quick start](../README.md#3ds-and-pc-at-home), from step 2.

The `portable.txt` file next to the program is what makes it portable: settings, log, backups and local server data all stay in this folder, and LaunchBox, ES-DE and the shortcuts start the program from here. Delete `portable.txt` to switch back to the normal install. See [ADR 0020](adr/0020-version-portable.md).

## Updates

The version shows next to the page title and in the menu of the icon near the clock. Once a day, the settings page and the icon ask GitHub for the latest release (turn off **Check GitHub for updates once a day** in **Starting games** to stop it). A newer version shows a bar at the top of the page, a line in the **Checks** list, and **Update to version X** in the menu of the icon (it opens the page).

Click **Update**:

1. The program of your system (`3dssavesync-<os>-<arch>`) and `SHA256SUMS` are downloaded from the release. The size and the SHA-256 must match, and the disk must have room: else nothing changes.
2. The running program is renamed `3dssavesync-<old version>` (`.exe` on Windows), and the new one takes its name. On a failure, the old one stays in place. Portable version: the program in its folder is updated.
3. The icon near the clock restarts, the settings open in a new tab, and the old page stops: close it.

The old program stays next to the new one: delete it when you want, or rename it back to go back to it. Then click **Pair the 3DS** again with the SD card in the PC: the card gets the `3dssavesync.cia` of the new version. A program you built yourself (version `dev`) never offers an update. See [ADR 0023](adr/0023-cia-inclus-et-mise-a-jour-du-pc.md).

## The icon near the clock

A 3dssavesync icon sits near the clock (Windows notification area, Linux system tray). It starts with your session. Right-click it:

- **Open 3dssavesync**: opens the settings page. On Windows, a double-click on the icon does the same; on Linux, a left click.
- **Sync all**: syncs the games of every closed emulator now, then a notification gives the result.
- **Upload now (N pending)**: only when uploads are pending (see [Pending uploads](#pending-uploads)). It uploads them now, then a notification gives the result.
- **Update to version X**: only when a newer version is out. It opens the settings page, with its **Update** button (see [Updates](#updates)).
- **Local server: running (http://…)**: with the local server, the address to enter on the 3DS, or the error when the server stopped. The icon program runs the local server itself: one program stays in memory, not two.
- **3dssavesync X.Y.Z**: the version of the program.

- **Quit**: removes the icon until the next session. With a local server, the item reads **Quit (stops the local server)**: the local server stops with it. A game started then shows "This PC's server is stopped", with how to start it again (open the settings and click **Save**).

The icon also syncs the games you start **without** 3dssavesync, for example by opening mGBA directly. When you close an emulator, it uploads the saves that changed. It also reads the server list all the time (local server: every 10 seconds; personal server: every minute). When the server has a version that this PC did not sync (from the 3DS, say), it gets it at once for the closed emulators, but only over a save that did not change since the last sync, and after a backup copy. Every 15 minutes, it syncs every closed emulator whatever the list says. On a conflict, a notification names the game and nothing is replaced: start the game through your frontend or shortcut to choose. A problem is notified once, not every 15 minutes nor at each close of an emulator; it is notified again only if it goes away and comes back. To turn this off, turn off **Also sync games started without 3dssavesync** in **Starting games**, then click **Save**. See [ADR 0024](adr/0024-synchro-sans-le-lanceur.md).

To remove the icon, turn off **Show the icon near the clock** in the part **Starting games**, then click **Save**. The local server then starts alone with the session (`3dssavesync serve`), as before version 3.7. Each **Save** restarts the icon with the new settings. The uninstall stops it first, so that the program can go to the Recycle Bin.

- **Windows**: the icon can hide behind the arrow `^` of the taskbar. Drag it next to the clock to keep it visible.
- **Linux**: KDE Plasma (Steam Deck in Desktop mode) shows it. GNOME shows it only with the extension **AppIndicator and KStatusNotifierItem Support** ([help](troubleshooting.md#the-icon-near-the-clock-does-not-show)).
- **macOS**: no icon yet. Use the **3dssavesync** shortcut.

Command: `3dssavesync tray`. A second one stops at once, without a message. See [ADR 0022](adr/0022-icone-pres-de-l-horloge.md).

## Configuration

The settings page writes `config.json` in the settings folder:

- Windows: `%APPDATA%\3dssavesync\config.json`
- Linux: `~/.config/3dssavesync/config.json`
- macOS: `~/Library/Application Support/3dssavesync/config.json`
- Portable version (a file `portable.txt` next to the program): `config.json` next to the program. The log, `copies` and the local server data `serveur` go there too. This folder must be writable: if it is not, the program stops with a message and never uses the folder above instead. See [ADR 0020](adr/0020-version-portable.md).

Another place: option `--config <file>`. Example: [`client/config.example.json`](../client/config.example.json). The field names are French.

| Field | Meaning |
|---|---|
| `url`, `jeton` | The server address and its access code. |
| `copies` | Folder of the backup copies (optional; default: `copies` next to `config.json`). |
| `serveur_local` | Optional: `{"port": 8765, "donnees": "…"}` for `3dssavesync serve`; `url` is then `http://127.0.0.1:<port>`. See the [server guide](guide-server.md). |
| `icone_horloge` | `false` only when the icon near the clock is turned off. Absent: the icon is shown. |
| `verifier_maj` | `false` only when the update check is turned off. Absent: once a day (see [Updates](#updates)). |
| `carte_preparee` | Date of the last successful **Pair the 3DS**, for the **Checks** list. |
| `titres_3ds` | Optional: names of 3DS games, `{"<title ID>": "<name>"}`, shown in messages and backup copy names. Older versions synced only these 3DS games; now every 3DS game syncs (see [3DS games](#3ds-games-azahar)), and this list only gives names. |
| `titres_3ds_off` | Optional: 3DS games that never sync, `["<title ID>", …]` (16 hexadecimal digits, as in the Azahar folder `title/00040000/<last 8 digits>`). See [3DS games](#3ds-games-azahar). |
| `alias` | Optional: `{"<ROM file name without extension>": "<key>"}`, for a ROM hack that keeps the key of its original game. See [ROM hacks](#rom-hacks). |
| `emulateurs.<name>.exe` | The emulator executable. |
| `emulateurs.<name>.profil` | Optional: the profile (table below). Default: the name of the entry. Useful for two installs of the same emulator. |
| `emulateurs.<name>.sauvegardes` | Optional: system → save folder (`DS`, `GB`, `GBA`; `3DS`: the `sdmc` folder). Default: the emulator setting. When present, the emulator handles only these systems. |
| `emulateurs.<name>.coeurs` | RetroArch only: system → core file. |
| `emulateurs.<name>.roms` | System → games folder (**Games folder (advised)** on the settings page). Used by the automatic sync, **Sync all** and the shortcuts (`launch`). |
| `emulateurs.<name>.processus` | Optional: name of the process to wait for. Default: the executable name. Useful for a Flatpak started by a script. |

Each entry of `emulateurs` syncs on its own: it has its own sync state (`bases/<name>.json`). This file also keeps a fingerprint of the server address and access code (never the access code itself): after a change of server or access code, the sync state is forgotten, and each game that differs from the server asks which save to keep. The log is `3dssavesync.log`, next to `config.json`.

## Profiles

Without `sauvegardes`, 3dssavesync reads the save folder from the emulator settings. It looks for the settings file next to the executable (portable install), then in the usual places of Windows, Linux (Flatpak and RetroDECK included) and macOS. Without a setting, the save is next to the ROM.

| Profile | Systems | Folder read from | Save file | State reloaded at start |
|---|---|---|---|---|
| `melonds` | DS | `melonDS.toml`: `SaveFilePath` | `<ROM>.sav`; ROM in a zip: name of the file inside | — |
| `mgba` | GB, GBA | `config.ini`: `savegamePath` | `<ROM or zip>.sav` | `autoload` (on by default; 3dssavesync starts mGBA with `-C autoload=0`, so only a game you open in mGBA yourself is affected) |
| `azahar` | 3DS | `qt-config.ini`: `sdmc_directory`, else `user/sdmc` | `sdmc/Nintendo 3DS/…/data/00000001/` (`main` for the Pokémon games, the whole folder for the others) | — |
| `retroarch` | the ones of `coeurs` | `retroarch.cfg`: `savefile_directory` and the sort options | `<ROM or zip>.srm` | `savestate_auto_load` |
| `vbam` | GB, GBA | `vbam.ini`: `BatteryDir` | `<ROM or zip>.sav` | `AutoLoadLastState` |
| `sameboy` | GB | (always next to the ROM) | `<ROM>.sav` | — |
| `desmume` | DS | Windows: `desmume.ini` next to the exe, `[PathSettings]` `Battery` (default `Battery` next to the exe); Linux: `~/.config/desmume` | `<ROM>.dsv`; ROM in a zip: name of the file inside | — |
| `skyemu` | DS, GB, GBA | next to the ROM; else "Save File/State Path" (`search_paths.bin`) if the `.sav` is already there or "Create new files in paths" is ticked | `<ROM or zip>.sav` | — (state written automatically, restored only by hand) |
| `nanoboyadvance` | GBA | `config.toml` next to the exe (macOS: `~/Library/Application Support/org.github.fleroviux.NanoBoyAdvance/`): `[general]` `save_folder`, if present | `<ROM or zip>.sav` | — |
| `bgb` | GB | (next to the ROM) | `<ROM>.sav` | — |

**DeSmuME**: the `.dsv` file holds the save, then a footer of 122 bytes. 3dssavesync removes the footer before it compares and uploads: the server gets the same raw save as the 3DS. On a download, it makes the backup copy, then puts back the footer of the existing `.dsv` (same size) or writes a new one, as DeSmuME does when it imports a `.sav`. A `.dsv` without a valid footer is not synced. macOS: folder not checked, set `sauvegardes`.

**SkyEmu, NanoBoyAdvance, BGB**: the save is raw. BGB adds a 48-byte clock trailer for GB games with a clock: 3dssavesync keeps it on the PC, as for mGBA. With NanoBoyAdvance, leave the extra arguments empty: the ROM must be the first argument. If you fill in "Save files" (Misc tab) in BGB, set the same folder in `sauvegardes`: 3dssavesync does not read this setting (undocumented `bgb.ini` key). BGB under Wine: `exe` = `wine`, `args_en_plus` = the path of `bgb.exe`, set `processus` (not tested).

**RetroArch cores**: melonDS DS, mGBA, Gambatte, SameBoy, VBA-M, gpSP, Beetle GBA. The `.rtc` file (clock of GB games) stays on the PC. Example:

```json
"retroarch": {
  "exe": "C:\\RetroArch\\retroarch.exe",
  "coeurs": {
    "DS": "C:\\RetroArch\\cores\\melondsds_libretro.dll",
    "GB": "C:\\RetroArch\\cores\\gambatte_libretro.dll",
    "GBA": "C:\\RetroArch\\cores\\mgba_libretro.dll"
  }
}
```

**gpSP and Beetle GBA**: these cores write a `.srm` file of fixed size (128 KiB for gpSP, 136 KiB for Beetle GBA), whatever the game. 3dssavesync uploads only the save data, at the size of the server version: it compares the same way as mGBA or the 3DS. It refuses to sync if the `.srm` has data outside this size, or if the server does not have this game yet: sync the game first from mGBA or the 3DS. On a download, it makes the backup copy, then writes a full `.srm`. Beetle GBA: keep the option `gba_use_mednafen_save_method` at `libretro` (default). Details: [ADR 0011](adr/0011-srm-gpsp-beetle-taille-du-serveur.md).

**GBA EEPROM and GB MBC2**: these saves have a different file in each emulator. 3dssavesync converts them, so that the 3DS and every PC emulator see the same save ([ADR 0012](adr/0012-eeprom-et-mbc2-forme-du-serveur.md)). Backup copies always keep the original bytes.

**State reloaded at start**: an emulator that reloads a save state can replace a version that just came from the server with an older game. After a download, 3dssavesync asks **Play anyway** or **Don't play**, and names the setting to change. Without a download, it only writes a warning in the log.

### 3DS games (Azahar)

Every 3DS game that has a save in Azahar syncs, not only the Pokémon games ([ADR 0028](adr/0028-archives-3ds-completes.md)):

- The 8 Pokémon games (X, Y, Omega Ruby, Alpha Sapphire, Sun, Moon, Ultra Sun, Ultra Moon) sync their `main` file, under the key `3DS-<title ID>`, as before.
- Every other game syncs all the files of its save folder `sdmc/Nintendo 3DS/…/title/00040000/<id>/data/00000001/`, subfolders included, as one archive under the key `3DSA-<title ID>`.
- Super Mario Maker never syncs: its save works only on the console that made it.

A game you never started in Azahar has no save folder. 3dssavesync doesn't create one: start the game once in Azahar, save in the game, then start it again through 3dssavesync. The Pokémon games are the exception: 3dssavesync can create their folder, as before.

On a download, 3dssavesync first makes a backup copy of the whole folder (a `.tar` file in the backup folder). A file that the new version doesn't have is moved to a folder with the same name as the `.tar` file, never deleted. Each file is written through a checked temporary file, then the folder is read back and compared with the server version. A damaged server version is refused, and nothing is written.

**Extra data** (extdata, [ADR 0031](adr/0031-extdata-3ds.md)): some games keep data outside their save (ghosts, photos, unlocked content). Each folder `sdmc/Nintendo 3DS/…/extdata/00000000/<ID>/` that has a `user` subfolder syncs the files of `user` as one archive, under the key `3DSX-<ID>`, with the same backup copy and checks as above. The name on the server is the game name followed by "(data)", or `Extdata <ID>` if no game matches. `metadata`, `icon` and `boss` are never read or written. NetPass and Super Mario Maker extra data never sync. A game turned off also turns off the extra data whose `<ID>` is `00` followed by digits 9 to 14 of its title ID (`0004000000033500` → `00000335`). Extra data with another ID still syncs (Pokémon Moon uses the extra data of Sun). If `user` is missing, start the game once in Azahar. Extra data larger than 16 MiB doesn't sync.

**Turn a game off**: on the settings page, open **3DS games**. It lists the 3DS games found in the Azahar folders of your emulators, with their name when 3dssavesync knows it, else their title ID. Untick a game to stop syncing it on this PC, and tick it to sync it again. The page saves your choice in `titres_3ds_off` in `config.json`, and changes nothing in the Azahar folders. You can also edit this field by hand, for example `"titres_3ds_off": ["0004000000033500"]`. The title ID is `00040000` followed by the name of the game's folder in `sdmc/Nintendo 3DS/…/title/00040000/`. A game turned off starts without sync, and the automatic sync skips it. The 3DS has its own list (**3DS games** screen).

Games that an older version synced through `titres_3ds` now use the new key `3DSA-`: their first sync uploads the whole folder, and the old key stays on the server with its history. Update the program on every PC, and the 3DS and Android apps, at the same time: an older version keeps using the old key.

### Custom profile

In the settings page, click **Add an emulator by hand**, then choose **Other emulator (custom)**. Fill in: name, executable, command line with `{rom}` and `{sauvegardes}`, systems, save folder of each system (required), save extension. The page shows the resulting command with an example ROM. In `config.json`, it is an entry with `args` (argument template) and `sauvegardes`:

```json
"myemulator": {
  "exe": "C:\\Emu\\emu.exe",
  "args": ["--battery-dir={sauvegardes}", "{rom}"],
  "sauvegardes": { "GBA": "C:\\Emu\\saves" },
  "extension": ".sav",
  "nom_interne": false
}
```

`{rom}` is the ROM (removed by `launch`, which starts the emulator without a game). `{sauvegardes}` is the save folder of the system. `nom_interne`: `true` if the emulator names the save after the file inside the zip, not after the zip. The save must be raw (a GB/GBA clock trailer is handled).

**Extra arguments** (built-in profile): field **Extra arguments (before the ROM)** of the page, or `args_en_plus` in `config.json` (for example `["-f"]` for full screen). They come just before the ROM. The profile's own arguments (`-C savegamePath=…` for mGBA, `-L <core>` for RetroArch) stay managed by 3dssavesync.

**Panda3DS**: not supported. Its only release (v0.9) reads and writes save files at a wrong position: 3dssavesync could upload a wrong 3DS save.

**No save after the game**: if a game has no save before the game and still none after, a notification gives the expected file. If you saved in the game, the folder or the extension of the emulator is wrong.

## Commands

```
3dssavesync run [--emulator <name>] <rom>
3dssavesync run [--emulator <name>] --rom <rom> -- <command…>
3dssavesync launch <name>
3dssavesync setup [--text] [--no-browser]   (or no argument)
3dssavesync repair
3dssavesync serve             (local server, see guide-server.md)
3dssavesync tray              (icon near the clock, and the local server)
3dssavesync restore [--yes] [<key> [<number>]]
```

The French flag names of older versions (`--texte`, `--sans-navigateur`, `--oui`) still work.

- **`run <rom>`**: one game. For frontends (LaunchBox, Playnite, ES-DE…). `--emulator` is required only when two emulators handle the same system.
- **`run --rom <rom> -- <command>`**: syncs the ROM, then runs the given command as is. For frontends that go through their own launcher (RetroBat) or a command prefix (Lutris).
- **`launch <name>`**: without a frontend. Syncs all games of the emulator (the ROMs of its `roms` folders, and the 3DS games that have a save in Azahar, plus the Pokémon games even if never started), starts the emulator without a game, then syncs everything when it closes. This is what the **3dssavesync &lt;emulator&gt;** shortcuts do. mGBA gets its save folder only if GB and GBA share the same folder.
- **`restore`**: see [Restore an old version](#restore-an-old-version).

A frontend that stops the program during the game (stop signal on Linux and macOS) does not prevent the upload: the program waits for the emulator to end. A forced stop (`SIGKILL`, "End task") cuts the upload; it goes out at the next launch.

## Pending uploads

The upload after a game failed (network cut, server off)? The save is written in `en-attente.json`, next to `config.json`. At the start of the next `run` or `launch`, whatever the game, 3dssavesync syncs it first, with the usual comparison. A conflict asks the usual question (**Keep PC save** or **Decide at the next start**). Nothing is ever overwritten without a comparison. The save stays pending while its emulator is open or the server does not answer.

## Restore an old version

The server keeps every version of every save. To make an old version the current one again:

1. Open **3dssavesync**, part **Games**.
2. Choose the game. The page lists its last 30 versions: date, device, size, and play time and trainer for a Pokémon game. A 3DS game other than the Pokémon games has no play time.
3. Click **Restore this version**, then confirm.

To keep a copy of a version, or to use it in another emulator, click **Download** on its line. The file is named `<key>-<date>.sav`. For a 3DS game other than the Pokémon games, and for 3DS extra data, it is a `.tar` archive of the save files.

In a terminal: `3dssavesync restore` lists the games of the server and their key. `3dssavesync restore <key>` lists the last 30 versions, with a number. `3dssavesync restore <key> <number>` restores that version after a confirmation (`--yes`: no question). On Windows, the command opens its own console, like `repair`.

Nothing is written on the PC. Each device gets the version at its next sync, after a backup copy. A device with a game not yet uploaded shows a conflict, and you choose. If an upload arrives between the list and the restore, the restore is refused and nothing is overwritten: show the list again. Details: [ADR 0016](adr/0016-restauration-depuis-le-pc-sans-ecriture-locale.md).

## ROM hacks

A ROM hack often keeps the game key of its original game (Pokémon Radical Red keeps the one of Fire Red). So that the two games never mix ([ADR 0014](adr/0014-rom-hack-et-alias.md)):

- `run`: 3dssavesync remembers the ROM of each synced game. Another ROM with the same key asks a question: **Sync separately** gives the hack its own save; **Play without syncing** starts it without sync. If the remembered ROM no longer exists (renamed, moved), the new one takes its place.
- `launch`: two ROMs with the same key in the `roms` folders are not synced; a notification names them.

To give a hack its own save before its first start, open **3dssavesync**, section **ROM hacks**, choose the ROM file, then click **Add**. The list shows the hacks with their own save; **Remove** puts a hack back under the key of its original game.

Then, for the 3DS, click **Pair the 3DS** again: it writes `sdmc:/3ds/3dssavesync/alias.ini`, so the 3DS gives the hack the same key as the PC. Keep the same ROM file name on the PC and on the SD card.

Behind the scenes, each hack gets an alias in `config.json` (`"alias": {"<ROM file name without extension>": "<key>"}`): a key of the ROM system that starts with a digit, such as `GBA-0A7K` (`0A7K` for DS, `GB-ALIAS-1F3C` for GB). No commercial game has such a key. The same ROM file name gives the same key on every PC.

## LaunchBox

The settings page adds, for each emulator, a **new** emulator "<title> (3dssavesync)", copied from the original emulator:

- application path = 3dssavesync; parameters per platform = `run --emulator <name>` (LaunchBox adds the ROM at the end);
- "hide console" unticked; archive extraction unticked for DS, GB and GBA (3dssavesync reads `.zip` files), kept for 3DS;
- it becomes the default emulator of its DS, GB, GBA and 3DS platforms.

The original emulator stays intact: to play without sync, choose it in LaunchBox. To go back, make it the default again. LaunchBox and BigBox must be closed (they rewrite `Emulators.xml` when they close). Copy before any change: `Data\Emulators.xml.avant-3dssavesync-<date>`.

An emulator already changed by hand to go through 3dssavesync is recognized: no duplicate is created.

## ES-DE

In `ES-DE/custom_systems` (the ES-DE or EmuDeck folder):

- `es_find_rules.xml`: emulator `3DSSAVESYNC` = the installed program;
- `es_systems.xml`: a command "3dssavesync (<name>)" first in the systems `nds`, `gb`, `gbc`, `gba`, `n3ds` (the first command is the default one). A system missing from the file gets a minimal block with only this command; to get the other ES-DE emulators back, remove this block.

ES-DE must be closed.

## Windows and messages

- **Conflict**: three buttons before the game (**Use server save**, **Keep PC save**, **Don't play**), two after (**Keep PC save**, **Decide at the next start**). The window says where the other version stays: in the server history (settings, **Games**), or in the `copies` folder for the PC one. After a game that uploaded a save, a notification says so. Closing the window = the last button, the safest.
- **State reloaded at start**, after a download: **Play anyway**, **Don't play**.
- **Before a game** started from a frontend or with `run`: a notification says which save the game starts with, for example "Pokémon Emerald: save downloaded (uploaded from the 3DS 2 h ago)." or "save up to date". No notification for a game that the server does not have yet. Windows hides notifications while a full-screen program has the focus (**Do not disturb**): you then find it in the notification center.
- **Information** (emulator already running, upload failed): a notification, nothing to confirm. The full text also goes to the log (`3dssavesync.log`).
- **Notification time**: the system decides. Windows: the setting **Settings > Accessibility > Visual effects > Dismiss notifications after this amount of time** (5 seconds by default); 3dssavesync keeps each notification at least 8 seconds, or that time plus 1 second. After a game, 3dssavesync ends only when its notifications end. macOS: choose the **Alerts** style for 3dssavesync in **System Settings > Notifications**: an alert stays until you close it. Linux: 3dssavesync asks for 15 seconds; some desktops (GNOME) keep their own time.
- **Two games at the same time** (a trade between Pokémon X and Y, for example): possible when both are started by 3dssavesync. Each one takes a lock (`en-cours` in the settings folder). Refused only if the same game already runs, or if the emulator was opened outside 3dssavesync (its game is then unknown). The same game twice (X and X) needs a second copy of the emulator, with its own save folder.
- **Tools**: Windows: native window and notification. macOS: `osascript` (part of the system). Linux: `zenity` or `kdialog` (the KDE one first under KDE), notifications with `notify-send`.
- **No window possible** (no tool, no display, for example over SSH): a conflict replaces nothing, the game uses the PC save, and the message goes to a notification and to the error output.
- **Language**: French if the system is in French, else English (Windows: interface language; Linux and macOS: `LANGUAGE`, `LC_ALL`, `LC_MESSAGES`, `LANG`, then the macOS language). The log stays in French.
- **Not tested on a device yet**: Linux, macOS, Steam Deck in Game mode (Gamescope).

Something does not work? See [Troubleshooting](troubleshooting.md).
