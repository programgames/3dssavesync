# Changelog

What changed in each release, for people who use 3dssavesync. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [3.16.1] - 2026-12-15

### Changed

- **3DS: the sync when the app opens is now off by default.** On a large list it held the app for minutes, with no button answering, before its question. **START** syncs everything as before, and **B** held stops it between two games. To sync when the app opens, set `synchro_auto=1` in `sdmc:/3ds/3dssavesync/config.ini`.

## [3.16.0] - 2026-12-15

### Added

- **PC: download any version of a save.** In the settings, part **Games**, each version has a **Download** link: keep a copy, or use it in another emulator.

### Changed

- **PC: a save from the 3DS reaches the PC in under a minute.** The icon near the clock now reads the server list all the time. A version this PC didn't sync (from the 3DS, the phone or another PC) starts a sync of the closed emulators at once: within about 10 seconds with the local server, about 1 minute with a personal server. Before, it could wait up to 15 minutes. The same rules apply: only over a save that didn't change since the last sync, after a backup copy, and a conflict is never settled alone.
- **PC: a notification before the game says which save it starts with.** For example "Pokémon Emerald: save downloaded (uploaded from the 3DS 2 h ago)." or "Pokémon Emerald: save up to date (uploaded from mgba (PC) 3 d ago).". You see that the sync worked without opening the settings.
- **PC: the settings open in their own window on Windows**, without tabs or address bar (Edge in app mode; the default browser if Edge is missing). They open on **Games**, now first in the menu, with the newest save first.
- **Plainer words everywhere.** The token is now the **access code**. **Prepare the 3DS SD card** is now **Pair the 3DS**. The part **Frontends and install** is now **Starting games**. The server choice asks **Where to keep your saves**: **On this PC (advised)** or **On my own server (advanced)**. Messages name the device ("uploaded from the 3DS", "uploaded from mgba (PC)") and your frontend (LaunchBox, ES-DE). The settings shortcut and the icon menu say **3dssavesync** and **Open 3dssavesync**; the old "3dssavesync settings" shortcut is removed when the new one is made. Nothing changes in the files: `config.json` and `config.ini` keep the key `jeton`.
- **3DS: "The PC isn't responding".** When the server is the local server of a PC and it doesn't answer, the 3DS names the PC and says to check that it is on.
- **3DS: the app syncs everything when it opens.** It uploads what changed on the 3DS, then asks once before the downloads that replace a 3DS save, as **START** does. Conflicts are left for you. Hold **B** to stop a sync between two games. To turn this off, set `synchro_auto=0` in `sdmc:/3ds/3dssavesync/config.ini`.
- **Faster save downloads on the 3DS.** The server now compresses a save when the device asks for it, and the 3DS app asks. A DS save that is mostly empty goes from 512 KB to a few KB. Update the server (Docker image or PC program) and the 3DS app to get it; an older one still works as before.
- **3DS: closing the lid no longer cuts a Restore.** A Restore from the History now keeps the 3DS awake until the server has the version, as uploads and downloads already did.

## [3.15.0] - 2026-11-30

### Added

- 3DS: next to the play time of a Pokémon game, the number of species caught in the national Pokédex ("152 h 30 · Pokédex 245 · Sacha"), from Red/Blue to Ultra Sun/Ultra Moon.
- 3DS: a development build shows its Git version (v3.14.0-2-g31f19dd) in Settings instead of only "Development build".

## [3.14.0] - 2026-11-29

### Added

- **PC: several games folders for one console.** In Emulators, the games folder now accepts several folders separated by a semicolon, for example `D:\Roms\gb;D:\Roms\gbc`. Game Boy games in one folder and Game Boy Color games in another now both sync with "Sync all" and the automatic sync.

### Changed

- **PC: clearer texts for a first-time user.** The settings page calls the ROM field **Games folder (advised)** and says what it is for (automatic sync, "Sync all", shortcuts). The server choice marks **Local server on this PC (advised)** and **Personal server (advanced)**, and explains the token and the Windows firewall question. **Checks** ends with **Every day**: how to play on the PC and on the 3DS. **ROM hacks** says to keep the same ROM file name on the SD card. The Conflict window says where the other version stays, and its second button is now **Decide at the next start**. "Repair frontends" is now **Set up LaunchBox and ES-DE**, and the page says what a frontend is. The SD card steps say to eject the card first. Errors point to the **Games** part of the settings, not to "the History".
- **PC: mGBA no longer reloads a save state over a downloaded save.** 3dssavesync starts mGBA with `-C autoload=0`, so the warning window after a download is gone. A game you open in mGBA yourself still follows your mGBA setting.
- **PC: a stopped local server is said plainly.** When the icon near the clock was closed, a game start says "This PC's server is stopped" and how to start it again. The icon menu now reads **Quit (stops the local server)**.
- **PC: a notification says when a save went up after a game** ("Save uploaded: Pokémon Emerald").
- **PC: "Same game, use this ROM".** When another ROM of an already synced game starts (a revision, a translation patch), the question now offers to use it with the same save, besides **Sync separately** for a ROM hack.
- **3DS: a save and its extra data download together.** When "Pokémon Omega Ruby" and "Pokémon Omega Ruby (data)" are both To download, **A** asks once: **Download both** (advised), or **This line only**. A game may compare its save and its extra data, so both should come from the same time. After you take the server version of a Conflict, the app offers the other one too.
- **3DS: clearer texts for a first-time user.** The first start says that the PC fills in the server and the token, and that the 3DS doesn't sync on its own. "Sync all" says that conflicts are left, and its summary counts them apart ("1 conflict to resolve", "2 not synced" instead of "3 skipped"). The Conflict screen says where the other version goes. The details show which side changed since the last sync, and which device sent the server version ("from PC"). A "(data)" line Not synced says that the save syncs on its own line. GB and GBA games: **X** is now **How you start it** (HOME Menu icon or ROM list). "Token refused" says where to find the token. "Not read" is now "Unavailable".
- **PC: an original ROM next to its modified copy no longer blocks "Sync all".** When two ROMs of the games folders contain the same game, the one already synced on this PC (the one you start from your frontend) syncs, and the other is skipped. Before, neither synced. If none of them was synced yet, nothing changes: neither syncs, and the message asks you to keep one.

### Fixed

- **3DS: the extra data of some games stayed Not synced.** "Pokémon Omega Ruby (data)" showed "can't be copied whole", with a `read …: FFFFFFFE` detail. The 3DS listing gave one size for a file and the opened file another, and the app refused the read. The app now takes the size of the opened file.

## [3.13.2] - 2026-11-19

### Fixed

- **PC: Pokémon Y, Omega Ruby, Moon and Ultra Moon now sync their extra data.** These games share their extra data with their twin game (Pokémon Y uses the one of Pokémon X). When you started one of them, the PC looked for the wrong folder, so their extra data never synced, and its Conflict could only be answered from the twin game. The PC now reads the right folder in the ROM.
- **3DS games: no more false Conflict when the extra data or the save grows.** Pokémon X and Y add a file for each battle video they record. The bigger archive was always seen as a Conflict, even when the server had not changed. Now the app uploads or downloads it as for any other change, after a backup copy. DS, GB and GBA saves of another size still ask, as before.

## [3.13.1] - 2026-11-09

### Fixed

- **Server: an empty token is refused.** With `NDSSYNC_TOKEN=` empty in `.env`, the Docker server let anyone read and upload saves. Now it doesn't start, and its log says why. The local server of the PC refuses an empty token too.
- **Server: a stray file no longer breaks the list.** A file left by hand in a game's folder (a copy named `x.sav`, for example) made the list of saves fail for every device, or could become the current version. Only real versions are read now.
- **PC: a save written during a sync is kept.** If the emulator saved the game between the start of a sync and the download, the download replaced that save without a backup copy. Now the PC reads the save again first, and stops if it changed, as Android does.
- **3DS: the save of the 8 Pokémon games is read back after a download**, like every other save. A difference now says that the written save is damaged, and the backup copy stays.
- **3DS and PC: a cut write is never uploaded.** 3DS extra data and the Azahar folder of a 3DS game on the PC change one file at a time. If the console or the PC stopped in the middle, the next sync saw a mix of old and new files, and a Conflict could upload that mix. Now the app marks the write before it starts: a mark left behind means the write was cut, and the next sync downloads the server version again, after a backup copy.

## [3.13.0] - 2026-11-09

### Added

- **3DS: a game you install again asks first.** Deleting a 3DS game deletes its save. Before, after you installed it again, its new save was uploaded over your progress on the server. Now the app sees that the game was installed again, and you choose which save to keep.
- **3DS games: their extra data syncs too.** Some games keep ghosts, photos or unlocked content outside their save, in their extra data. It now syncs with the game, on the 3DS, the PC (Azahar) and Android (Azahar), with a backup copy first. Games that share it (Pokémon X and Y, for example) share it on the server too. Turning a game off stops its extra data as well. Update the server first.
- **Every 3DS game now syncs, not only Pokémon.** On the 3DS, the PC (Azahar) and Android (Azahar), every 3DS game with a save is synced, with all its save files. New games are on; turn one off in the 3DS settings, in the game details on Android, or with `titres_3ds_off` on the PC. The 8 Pokémon games work as before. **Update the server and every device first**: an older server refuses these games, and an older device doesn't see them.
- **PC settings page: turn a 3DS game on or off.** The new **3DS games** part lists the games of your Azahar folders, each with a switch. Untick a game to stop syncing it on this PC. Before, you had to edit `titres_3ds_off` in `config.json` by hand. A game's extra data follows the game, and a game without a known name shows the name your 3DS gave it on the server.
- **3DS: a journal of what the app did.** `sdmc:/3ds/3dssavesync/journal.log` lists each upload, download and restore, with its result. Join it to a bug report. It never holds your server address or token.
- **3DS: your own HTTPS certificates.** A server with a private CA or a self-signed certificate now works: put its certificate in `sdmc:/config/ssl/cacert.pem`, as for other homebrew.
- **3DS: the QR code for the Android app.** Settings > **Phone** > **A** shows the same QR code as the PC settings page, so a phone can connect to a Docker server without the PC.
- **3DS: a note when the server is slow.** After 5 seconds without an answer, the screen says that the server is slow to answer.
- **3DS: turn off the daily update check.** Settings > **Version** > **Y** (`verifier_maj=0` in `config.ini`): the app no longer contacts GitHub at start. **A** on **Version** still checks when you ask.
- **Server: the Docker image now runs on ARM machines too** (Raspberry Pi, most NAS), as well as on x86 PCs. Docker picks the right one by itself.
- **Server: `verify` checks your history.** `docker compose exec 3dssavesync python /app/server.py verify` reads every saved version again and lists any whose content changed on the disk since it was saved. Run it after a disk problem, or before you trust an old backup.
- **Server: `report` shows what uses the disk.** `docker compose exec 3dssavesync python /app/server.py report` lists each game, largest first, with its number of versions, its size and the dates of its oldest and newest version, then the totals.

### Changed

- **3DS: old backup copies are removed.** The 3DS now keeps the last 10 backup copies of each game in `copies/`, and removes the older ones after it makes a new copy. Before, the copies stayed until you removed them, and a full SD card blocked the next download. Copies made by an older version keep their old name and are never removed.
- **3DS: large saves need less memory.** A download of a big save or extra data now holds two copies in memory at most, not three. If the console still lacks memory, the app says so before it changes anything.
- **Another server or token asks first.** When you point a device at another server, or change its token, it forgets what it synced before. A game that differs from the new server then asks which save to keep, instead of being replaced. Games that are the same on both sides stay in sync.
- **3DS: closing the lid no longer cuts a sync.** The console doesn't go to sleep during an upload, a download or an app update.

### Fixed

- **Android: an emulator added twice lists its games once.** Two entries with the same folders showed each game twice. The second entry now says so in **Emulators**, and you can remove it; the app also refuses a folder that would make two entries the same. The QR code text now says that the 3DS shows it too (**Settings > Phone**).

## [3.12.0] - 2026-11-08

### Added

- **Android: the app updates itself.** When a new version is out, a card at the top of **Games** offers it. **Update** downloads it from GitHub, checks it, and Android asks you to confirm. Your settings, saves and backup copies stay. You can turn the check off in **Settings**. Install this version by hand one last time.

## [3.11.4] - 2026-11-08

### Fixed

- **PC: no more false "ROM hack" question with zipped ROMs.** LaunchBox extracts the same archive into a different temporary folder from time to time. 3dssavesync now sees that both copies hold the same game, and syncs it without asking.

## [3.11.3] - 2026-11-07

### Fixed

- **PC settings page: no false "SD card not prepared" warning.** If you installed the 3DS homebrew another way (FTP, FBI), the "all ready" list now sees that your 3DS already syncs with the server.

## [3.11.2] - 2026-11-06

### Added

- **Android: the backup copies are in the history of each game.** Open a game, tap **Show the history**, and look under **This phone**: put a copy back, or save it to a folder you can open (Downloads, for example). Before, the copies were in a folder that file managers on the phone cannot open.

### Fixed

- **PC: no more "unknown games folder" notification after each Windows start.** If you start your games from a frontend such as LaunchBox, you don't need a games folder: these games sync anyway. The settings page now says which games folders are not set, and **Sync all** still lists them.

## [3.11.1] - 2026-11-04

### Fixed

- **Android: "Scan the PC's QR code" works again.** In 3.11.0 the scanner said it was not ready on every phone. Install 3.11.1 over 3.11.0.
- **3DS: no more frozen screen during a transfer.** After A on a game, "Uploading…" or "Downloading…" shows at once with the game name.
- **3DS: the next DS game starts faster** after 3dssavesync used the network (about 10 s instead of 20 s on a New 3DS XL).

### Changed

- **PC notifications**: each problem is notified once, and a notification stays as long as your system setting says (Windows: "Dismiss notifications after").

## [3.11.0] - 2026-11-04

### Added

- **Android app.** The first release of the Android client: download `3dssavesync-android.apk` from this release and install it. It syncs melonDS, DraStic, RetroArch, Azahar, NooDS and other emulators with your server, and scans the QR code of the PC settings page to set itself up. Later versions install over it: never uninstall it, because that deletes its backup copies. See the [Android guide](docs/guide-android.md).
- **Guided first run on Android**: server, emulator, folders, with the emulators installed on your phone first. The folder picker opens at the usual folder and tells you how many saves it found.

### Safety

- On Android, a save an emulator writes back after a download, or a write the phone interrupted, is shown as a conflict to resolve, never uploaded on its own.

## [3.10.0] - 2026-11-04

### Added

- **Virtual Console on the 3DS.** Game Boy and Game Boy Color games bought on the eShop are synced like your ROMs (Luma3DS needed). A Virtual Console game and the mGBA forwarder of the same game are both synced: play either one, and **Sync all** brings your progress to the other, even to a Virtual Console game you never started.
- **Pokémon play time of the server version on the 3DS.** For a Pokémon game that is not in sync, the bottom screen shows the play time and trainer of the server version under **On the server**, and **Sync all** lists both before replacing a save.
- **QR code for your phone.** On the **Server** step of the PC settings page, **Show the QR code** gives the server address and token to the Android app, which is coming soon. The code stays hidden until you click.

## [3.9.0] - 2026-11-04

Not released on its own: these changes come with 3.10.0.

### Added

- **Sync without the Launcher.** The icon near the clock uploads your save when you close an emulator you opened yourself, and every 15 minutes gets new versions from the server for closed emulators, only over a save that did not change, after a backup copy. A conflict gives a notification and replaces nothing. You can turn it off in **Frontends and install**.

## [3.8.0] - 2026-11-04

Not released on its own: these changes come with 3.10.0.

### Added

- **Big game lists on the 3DS.** Tabs for All, To do, DS, GB, GBA and 3DS (L and R), page jumps (left and right), and a **Search** button on the touch screen. The search ignores accents: "pokemon" finds "Pokémon".
- **List order** in the 3DS settings: to do first (as before), by name, or last played.
- **Games page** in the PC settings (it was History): a filter per console, a sort by name or last save, the date and device of each game's last save, and the play time and trainer of Pokémon games. The search ignores accents and matches every word.
- **Sync all on the PC**, in the Games page and in the menu of the icon near the clock: syncs the games of every closed emulator without starting one. A game in conflict is left as it is until you start it.

### Changed

- The 3DS app has no game limit any more (it stopped at 512 ROMs), and you can tick up to 256 3DS games (64 before).
- In the 3DS game choice, ticked games come first.

## [3.7.0] - 2026-11-04

Not released on its own: these changes come with 3.10.0.

### Added

- **Icon near the clock** (Windows, Linux). Right-click it to open the settings, upload pending saves now, or see whether the local server runs. It starts with your session and runs the local server itself, so only one program stays in memory.
- **Portable version.** Put `portable.txt` next to the program and everything stays in that folder: settings, backup copies, server data. Handy on a USB stick or in the LaunchBox folder. Releases include a Windows `.zip` and a Linux `.tar.gz` ready to use.
- **The 3DS app updates itself** from GitHub, when you ask for it in its settings. It checks the download before it installs it.
- **The PC program updates itself** from the settings page. The old program stays next to the new one, in case you want to go back.
- **Guided first start.** Without settings, the page walks you through four steps: server, emulators, 3DS SD card, done.
- **Prepare the 3DS SD card** now also copies `3dssavesync.cia`, the same version as the PC program, so you install the 3DS app with FBI from the card. The page warns when the card is locked, full, or has no FBI, and never replaces a newer app with an older one.
- **Checks** ("Is everything ready?"): one list in the settings page that tells you what's left to do, with a button to fix each line.
- When you add an emulator that LaunchBox already knows, its extra arguments (like `-f` for full screen) are offered for 3dssavesync too.
- A new icon for the 3DS app, its banner, and the Windows program.
- Each release now publishes `SHA256SUMS`.

### Changed

- **Redesigned settings page**: status badges at the top, one row per emulator with a switch, a dark theme, and emulators you don't use folded away.
- **Redesigned 3DS app**: one word per game state, clearer details ("Same version as the server", "5 h ago · from pc"), side-by-side cards for a conflict, a progress bar, and a footer that shows when the server list was last read.
- Messages on the PC, in the settings page and on the 3DS are rewritten in plainer French and English. Errors say what to do, then give the technical detail on its own line.
- A Scoop install of an emulator shows once, with its real program, instead of twice.
- Command-line flags have English names: `setup --text`, `setup --no-browser`, `restore --yes`, `uninstall --yes`. The French names (`--texte`, `--sans-navigateur`, `--oui`) still work.

### Fixed

- Uninstalling no longer removes the LaunchBox emulators that versions 1 and 2 changed in place (melonDS, mGBA, Azahar, RetroArch). It points them back to their real program, gives RetroArch its core back, and tells you when a platform ends up with two default emulators.
- The 3DS app no longer shows an impossible Pokémon play time.
- The 3DS list of 3DS games (`titres.ini`) can no longer end up empty after a power cut while it is saved.
- Two backup copies of the same game made in the same second on the 3DS no longer share a name.
- The 3DS app reads the server list more strictly: a field missing from one game is no longer taken from the next one.
- Uninstalling recognises LaunchBox emulators whose title contains an apostrophe.
- The server answers with an error instead of dropping the connection when it cannot write to its disk.

### Removed

- The old PowerShell launcher (`pc/sync.ps1`) and the `migrate-v2` command that imported its settings. Version 2 installs should set up 3dssavesync from the settings page.

## [3.6.1] - 2026-11-03

### Added

- **Uninstall**, from the settings page or `3dssavesync uninstall`. LaunchBox and ES-DE get their original emulators back, and the shortcuts and the program go to the Recycle Bin. Your saves and backups stay.

## [3.6.0] - 2026-11-03

### Added

- **Restore an old version** of any save from the PC, in the new History part of the settings page.
- **ROM hacks** can keep a save of their own, without changing any file.
- **Game names** are stored on the server, so lists show names instead of keys.
- ROMs in subfolders on the 3DS.
- A failed upload is retried at the next game.

### Changed

- **Simpler first start**: the local server is the default, and the PC writes the 3DS settings to the SD card, so there's nothing to type on the 3DS.
- New settings page with a side menu and a status bar.
- Clearer messages on the PC and the 3DS, each saying what to do.
- All documentation is now in English, with a troubleshooting guide.

### Fixed

- Some Game Boy ROMs crashed the PC program while it read their key.
- ROMs in a format the program can't read (`.7z`) now start without sync, with a message.
- The 3DS writes its settings and sync state through a checked temporary file.

## [3.5.0] - 2026-11-02

### Fixed

- GBA games with EEPROM saves and Game Boy games with MBC2 saves now sync between emulators that store them differently.

## [3.4.0] - 2026-11-02

### Added

- Profiles for SkyEmu, NanoBoyAdvance and BGB.
- RetroArch cores gpSP and Beetle GBA.
- **Open** buttons in the settings page start an emulator with a sync before and after.

## [3.3.1] - 2026-11-02

### Added

- Two different games can run at the same time (for a Pokémon trade, for example).

## [3.3.0] - 2026-11-02

### Added

- DeSmuME profile.
- Play time and trainer name for every main Pokémon game from Red and Blue to Ultra Moon, shown when you have to choose between two versions.

### Fixed

- Game Boy and GBA clock data is recognised for every save size, so saves with a clock sync between emulators.

## [3.2.0] - 2026-11-02

### Changed

- The 3DS app is now drawn with graphics instead of a text console, and shows the date and play time of both versions in a conflict.

## [3.1.0] - 2026-11-02

### Added

- A 3DS Pokémon game never started in Azahar gets its save from the server.

## [3.0.0] - 2026-11-01

First release under the name 3dssavesync.

- One PC program for Windows, Linux and macOS, with profiles for melonDS, mGBA, Azahar, RetroArch, VBA-M and SameBoy.
- A settings page in your browser, which sets up LaunchBox, ES-DE and shortcuts.
- A local server built into the PC program, or your own Docker server with automatic HTTPS.
- A 3DS app for DS, Game Boy, GBA and native 3DS games, in French and English.

[Unreleased]: https://github.com/programgames/3dssavesync/compare/v3.16.1...HEAD
[3.16.1]: https://github.com/programgames/3dssavesync/compare/v3.16.0...v3.16.1
[3.16.0]: https://github.com/programgames/3dssavesync/compare/v3.15.0...v3.16.0
[3.15.0]: https://github.com/programgames/3dssavesync/compare/v3.14.0...v3.15.0
[3.14.0]: https://github.com/programgames/3dssavesync/compare/v3.13.2...v3.14.0
[3.13.2]: https://github.com/programgames/3dssavesync/compare/v3.13.1...v3.13.2
[3.13.1]: https://github.com/programgames/3dssavesync/compare/v3.13.0...v3.13.1
[3.13.0]: https://github.com/programgames/3dssavesync/compare/v3.12.0...v3.13.0
[3.12.0]: https://github.com/programgames/3dssavesync/compare/v3.11.4...v3.12.0
[3.11.4]: https://github.com/programgames/3dssavesync/compare/v3.11.3...v3.11.4
[3.11.3]: https://github.com/programgames/3dssavesync/compare/v3.11.2...v3.11.3
[3.11.2]: https://github.com/programgames/3dssavesync/compare/v3.11.1...v3.11.2
[3.11.1]: https://github.com/programgames/3dssavesync/compare/v3.11.0...v3.11.1
[3.11.0]: https://github.com/programgames/3dssavesync/compare/v3.10.0...v3.11.0
[3.10.0]: https://github.com/programgames/3dssavesync/compare/v3.6.1...v3.10.0
[3.9.0]: https://github.com/programgames/3dssavesync/compare/v3.6.1...v3.10.0
[3.8.0]: https://github.com/programgames/3dssavesync/compare/v3.6.1...v3.10.0
[3.7.0]: https://github.com/programgames/3dssavesync/compare/v3.6.1...v3.10.0
[3.6.1]: https://github.com/programgames/3dssavesync/compare/v3.6.0...v3.6.1
[3.6.0]: https://github.com/programgames/3dssavesync/compare/v3.5.0...v3.6.0
[3.5.0]: https://github.com/programgames/3dssavesync/compare/v3.4.0...v3.5.0
[3.4.0]: https://github.com/programgames/3dssavesync/compare/v3.3.1...v3.4.0
[3.3.1]: https://github.com/programgames/3dssavesync/compare/v3.3.0...v3.3.1
[3.3.0]: https://github.com/programgames/3dssavesync/compare/v3.2.0...v3.3.0
[3.2.0]: https://github.com/programgames/3dssavesync/compare/v3.1.0...v3.2.0
[3.1.0]: https://github.com/programgames/3dssavesync/compare/v3.0.0...v3.1.0
[3.0.0]: https://github.com/programgames/3dssavesync/releases/tag/v3.0.0
