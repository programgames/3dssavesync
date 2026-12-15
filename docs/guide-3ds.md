# 3DS guide

The 3dssavesync app lists your games with their state, and syncs them with the server.

**The app can sync everything when it opens**, as **START** does: it uploads what changed on the 3DS, then asks once before the downloads that replace a 3DS save. Conflicts and duplicates are left for you. This is off by default: on a large list it holds the app for minutes. To turn it on, set `synchro_auto=1` in `config.ini` ([Files on the SD card](#files-on-the-sd-card)). Hold **B** to stop it: the transfer in progress ends first.

![3DS app: game list and details](images/homebrew-en-1.png)

## Buttons

| Button | Action |
|---|---|
| Up / Down | choose a game |
| **A** | the action of the game: upload, download, or resolve the conflict |
| **X** | GB and GBA games, **How you start it**: from a HOME Menu icon (mGBA forwarder) or from the ROM list ([forwarder guide](guide-forwarders.md#switch-program-for-a-game-x-button-in-3dssavesync)) |
| **Y** | read the server again |
| **START** | sync all games. Conflicts and duplicates are skipped: the confirmation says so, and the summary counts the conflicts to resolve. One confirmation lists the downloads that replace a 3DS save. Hold **B** to stop between two games. |
| **SELECT** | settings |
| **B** | quit |

You can also touch the buttons on the bottom screen.

## Game states

| State | Meaning |
|---|---|
| In sync | the 3DS and the server have the same save |
| To upload | the 3DS save is newer: **A** uploads it to the server |
| To download | the server save is newer: **A** downloads it, after a backup |
| Conflict | both changed since the last sync: **A** lets you choose (A keeps the 3DS save, X uses the server save, B does nothing). Only one goes on; the other stays in the History of the server, or in `copies/` for the 3DS one |
| Duplicate | two ROMs give the same game: keep one, or [give the hack its own save](troubleshooting.md#a-rom-hack-is-not-synced) |
| Unknown | the server is unavailable (with the local server of a PC: "The PC isn't responding"): press **Y** |

The top of the list counts the games in each state (counters that do not fit are left out, "in sync" first). The bottom line shows the server, when it was read, and your place in the list. The bottom screen shows the details of the chosen game (**Since last sync**: which side changed), and the message of the last action in a band above the buttons: a red line on its left means a failure, green a success.

## Settings (SELECT)

| Line | Default | Meaning |
|---|---|---|
| Server | — | address of the server, for example `http://192.168.1.20:8765` (local server) or `https://saves.example.com` |
| Access code | — | the access code of the server |
| DS ROMs | `sdmc:/roms/nds` | DS ROM folder (TWiLight Menu++) |
| DS saves | `sdmc:/roms/nds/saves` | TWiLight Menu++ default. Empty = next to the ROM. |
| GB ROMs | `sdmc:/roms/gb` | GB and GBC ROM folder (TWiLight Menu++) |
| GB saves | empty | empty = next to the ROM (TWiLight Menu++). The mGBA forwarder save wins if it exists. |
| GBA ROMs | `sdmc:/roms/gba` | GBA ROM folder |
| GBA saves | empty | empty = next to the ROM (open_agb_firm with `useSavesFolder=false`). With `useSavesFolder=true`: `sdmc:/3ds/open_agb_firm/saves`. |
| 3DS games | all | every native 3DS game with a save is synced. Untick a game to turn it off ([Native 3DS games](#native-3ds-games)). |
| Connection | | **Not tested**, **OK** or the reason of the failure. **A** tests the address and the access code. |
| Phone | | **Android app** once **Server** and **Access code** are set, otherwise what is missing. **A** shows the QR code of the Android app on the top screen: in the app, tap **Scan the PC's QR code** and point the phone at it. **B** closes it. The QR code holds the access code: it shows only while it is open. |
| Version | | the installed version and its state, for example `3.7.0 · Up to date` or `3.7.0 · 3.7.1 available`. **A** checks for a new version, then offers to install it ([Updates](#updates)). **Y** turns the daily check on or off; when it is off, the line ends with `· auto check off`. |

A setting left empty shows its default in grey (**Next to the ROM**). **Server** and **Access code** show **Required** while they are empty. The action of **A** is written on the right of the chosen line.

The PC fills in **Server** and **Access code** when you click **Pair the 3DS** on its settings page, with the SD card in the PC. The other lines keep their value.

## ROMs in subfolders

3dssavesync reads the ROM folders and their subfolders, up to 4 levels deep. It skips folders named `saves`, `3ds`, `luma`, `mGBA`, `Nintendo 3DS`, and folders that start with `.` or `_` (such as `_nds`).

The save of a ROM in a subfolder is where your 3DS app writes it:

| Save setting | Save of `<roms>/<subfolder>/X.nds` |
|---|---|
| `<roms>/saves` (TWiLight Menu++ default) | `<roms>/<subfolder>/saves/X.sav` |
| empty, or the ROM folder | `<roms>/<subfolder>/X.sav` |
| another folder | `<saves>/X.sav` |

3dssavesync reads 512 games at most.

## Files on the SD card

All in `sdmc:/3ds/3dssavesync/`:

| File | Content |
|---|---|
| `config.ini` | server, access code, folders, list order, `verifier_maj` (`0`: no daily update check, [Updates](#updates)) and `synchro_auto` (`1`: sync all when the app opens) |
| `base.ini` | the last synced state of each game, and the install date of each 3DS game: a game you install again asks before its new save replaces the server's. It also keeps a fingerprint of the server address and access code (never the access code itself): after you change either, every game that differs from the server asks which one to keep. Do not delete it: without it, every changed game shows a conflict. |
| `journal.log` | what the app did: each upload, download and restore, with its result. Join it to a bug report. It never holds your server address or access code. It stays small: past 128 KB it becomes `journal.log.1`. |
| `titres-off.ini` | the 3DS games you turned off, one title ID per line. Every other 3DS game with a save is synced. |
| `titres.ini` | older versions only: the 3DS games to sync. This version reads it once, turns off the games it doesn't list, then no longer uses it. |
| `alias.ini` | optional: ROM hacks with their own save, written by the PC (settings page, **Pair the 3DS**): `Pokemon Radical Red=GBA-0A7K` ([details](troubleshooting.md#a-rom-hack-is-not-synced)) |
| `maj.ini` | the day of the last update check, the latest version seen on GitHub, and the version that ran last (read by the PC: it does not copy an older `.cia` to the card) |
| `copies/` | backup copies made before a save is replaced. The last 10 copies of each game are kept, older ones are removed. Copies made by an older version of the app are never removed: remove them by hand when you no longer need them. A 3DS game other than the 8 Pokémon games is copied as one `.tar` file that holds all of its save files. Extra data is copied the same way, in its own `.tar` file. |

Outside this folder, `sdmc:/config/ssl/cacert.pem` (optional, shared with other homebrew): the certificate of your own CA, for a server that has no Let's Encrypt certificate ([HTTPS and the 3DS](guide-server.md#https-and-the-3ds)).

## Updates

Once a day, when the app starts, it asks GitHub for the latest version. This takes a few seconds. If a newer version exists, the bottom screen shows:

> Version 3.7.0 available (SELECT) *(Version 3.7.0 disponible (SELECT))*

To install it:

1. Press **SELECT**.
2. Choose the **Version** line, and press **A** (**Update**). The app asks GitHub again.
3. Read the question, and press **A** (**Update**) to accept, or **B** to cancel.
4. Wait. The app downloads the new version, checks it, then installs it.
5. Press **A** to close the app. Start it again from the HOME Menu (`.cia`) or from the Homebrew Launcher (`.3dsx`).

Nothing is installed without your choice. The update does not touch your saves, your settings, or `base.ini`.

- The installed `.cia` is replaced by the new `.cia`. If you started the `.3dsx` from the Homebrew Launcher, that `.3dsx` file is replaced instead (the old one is kept as `.bak` until the new one is in place). Started with 3dslink, the app does not update itself.
- Before it installs, the app compares the SHA-256 of the downloaded file with the `SHA256SUMS` file of the same GitHub release. If they differ, nothing is installed.
- If something fails, the old version stays. The **Version** line of the settings shows what happened, what to do, and a code: see [Troubleshooting](troubleshooting.md#update-messages).
- No network, or GitHub does not answer: the app works as before. It tries again the next day, or when you press **A** on **Version**.
- A version built from the source code (`dev`) never offers an update.

To turn off the daily check, press **SELECT**, choose the **Version** line, and press **Y**. Then press **B** to save. The app no longer contacts GitHub at start and shows no "Version X available" note. **A** on **Version** still checks when you ask. Press **Y** again to turn the check back on. The setting is `verifier_maj=0` in `config.ini`, like `verifier_maj` on the PC.

You can always install a version by hand: download `3dssavesync.cia` from the [releases page](https://github.com/programgames/3dssavesync/releases), and install it with FBI.

## Native 3DS games

Every 3DS game with a save is synced: installed games and the game card in the slot. A new game is synced as soon as it has a save. A game you never started has no save, so it is not in the list: start it once and save.

- The 8 Pokémon games (X, Y, Omega Ruby, Alpha Sapphire, Sun, Moon, Ultra Sun, Ultra Moon) sync their `main` file, as before.
- Every other game syncs all the files of its save at once, as one archive. A save larger than 16 MB, or with a file path longer than 100 characters, stays **Not synced**, with the reason under the game. Nothing in it is changed.
- Super Mario Maker is never synced: its save works only on the console that made it.
- Extra data (extdata) is synced too, as a separate line: "Pokémon X (data)". Some games keep ghosts, photos or unlocked content there, outside their save. Several games can share one extra data (Pokémon X and Y): it then has one line, with the name of the first game. It syncs while at least one of its games is on. When a save and its extra data are both To download, **A** asks once: **Download both**, or **This line only** (**X**). After you take the server version of a Conflict, the app offers the other one too. A "(data)" line Not synced does not stop its save: the save syncs on its own line. A game that never made extra data has no such line. The limits of a save apply (16 MB, paths of 100 characters). NetPass extra data (SpotPass downloads) is never synced.
- Virtual Console games are in the **GB** tab ([below](#virtual-console-games-game-boy-game-boy-color)), not here.

To turn a game off:

1. Press **SELECT**.
2. Choose the **3DS games** line, and press **A** (**Choose**).
3. Choose the game, and press **A** (**Turn off**). The box is ticked when the game is synced.
4. Press **B** (**Save and go back**).

A turned-off game is no longer in the list, and 3dssavesync doesn't read or change its save. Press **A** again on it to turn it back on. Its extra data stays in the list if another game that uses it is on.

If you used an older version and ticked games in **3DS games**, this version keeps your choice: the games that were not ticked are turned off. A game you ticked that is not a Pokémon game syncs under a new name on the server: the first sync uploads its whole save, and the old version stays in its history on the server. Update 3dssavesync on every device (3DS, PC, Android) before you sync these games: an older version keeps the old name.

The PC keeps its own list of turned-off games: `titres_3ds_off` ([PC guide](guide-pc.md#3ds-games-azahar)).

## Virtual Console games (Game Boy, Game Boy Color)

Game Boy and Game Boy Color games bought on the eShop show up by themselves in the **GB** tab, marked **GB VC**. There is nothing to tick. They need Luma3DS: the app reads the game's ROM to know which game it is, so that the save goes to the same place as the cartridge ROM on your PC or in mGBA.

- A Virtual Console game and the mGBA forwarder (or TWiLight Menu++ ROM) of the same game are two separate lines, and both are synced. Play the one you like: after a **Sync all**, the other one gets your progress. If you play both without syncing in between, you get a conflict and choose which one to keep.
- A Virtual Console game you never started has no save yet. **A** on it, or **Sync all**, creates its save from the server version, so you can continue your game there right away.
- Gold, Silver and Crystal: each copy keeps its own clock, so the time of day in the game can change when you switch.
- A game with restore points stays **Not synced**: a restore point could bring an older game back over the synced one.
- The **Key** line under the game shows which game it is. If the ROM can't be read, the game stays **Not synced**, with the step that failed, and nothing is changed.

Something does not work? See [Troubleshooting](troubleshooting.md#3ds).
