# Plan « idées des projets voisins »

> Working notes (French), kept for the record of design decisions.

Sources étudiées (décembre 2026) : [SaveSync](https://github.com/coolguy1842/SaveSync) et [SaveSyncd](https://github.com/coolguy1842/SaveSyncd) (coolguy1842), [Citrahold-3DS](https://github.com/regimensocial/Citrahold-3DS), [Citrahold-Server](https://github.com/regimensocial/Citrahold-Server), [Citrahold-Web](https://github.com/regimensocial/Citrahold-Web) et [citraholdUI](https://github.com/regimensocial/citraholdUI) (regimensocial).

Six agents ont étudié chaque idée dans notre code. Les points clés ont été vérifiés dans le code (voir « Vérifié »).

Règles inchangées : aucune perte de sauvegarde, un Conflit n'est jamais résolu seul, synchro à trois points par hash (ADR 0001), le serveur n'efface rien (ADR 0004).

## Correction de la première analyse

Trois idées existent déjà. Rien à faire :

| Idée | Où c'est déjà fait |
|---|---|
| Supprimer la secure value après l'écriture d'une save 3DS | `remove_secure_value`, `3ds/source/titles3ds.c:66-70`, appelée par `write_title_save`, `write_archive` et `create_vc_save`, après le commit. Jamais pour les extdata (pas de secure value). ADR 0009, 0025, 0028. |
| Bloquer la veille pendant un transfert | `awake_transfer`, `3ds/source/main.c:2159-2176`, autour de `upload_save` et `download_save`. |
| Bloquer HOME | Inutile : libctru traite HOME seulement dans `aptMainLoop`, qu'aucun transfert n'appelle. Un appui attend la fin de l'écriture (commentaire `main.c:2156`). |
| Rotation de `journal.log` | `append_log`, `3ds/source/files.c:59-76` : à 128 Ko, le fichier devient `journal.log.1`. Testé (`3ds/test/test_files.c:75-83`). |

## Décisions

| # | Feature | Décision | Effort |
|---|---|---|---|
| 1 | Bloquer la veille pendant la restauration depuis l'Historique (3DS) | À faire | S |
| 2 | Compléter `docs/design.md` (champs `version`, `age`, `code`, `X-Client`) | À faire | S |
| 3 | Compression gzip des téléchargements | À faire | S |
| 4 | Télécharger une version depuis la page PC | À faire | S |
| 5 | Scanner le QR code du PC avec la caméra de la 3DS | À faire | M |
| 6 | Vue en grille avec icônes (3DS) | À faire si l'utilisateur la veut | M |
| 7 | Envoi manuel d'une save depuis la page PC | Sous condition : seulement pour un cas réel sans exécutable | S–M |
| 8 | Archives 3DS par la carte SD (lever la limite de 16 Mio) | Sous condition : seulement si un jeu réel dépasse 16 Mio | M |
| — | Envoi incrémental fichier par fichier (SaveSyncd) | Rejeté | L |
| — | Description OpenAPI | Rejeté (remplacé par #2) | S |
| — | Page web sur le serveur Docker (Citrahold-Web) | Rejeté | M |
| — | Message du serveur (MOTD de Citrahold) | Rejeté | M |
| — | Code court de 5 caractères + découverte UDP (Citrahold) | Rejeté (remplacé par #5) | L |
| — | Journaliser l'échec de la suppression de la secure value | Rejeté sauf rapport d'utilisateur | S |
| — | Comptes, e-mails, Game ID manuels (Citrahold) | Rejeté : contraire à « pas de compte, rien à configurer » | — |

Ordre proposé : 1, 2, 3, 4 (petits, indépendants), puis 5, puis 6. Les #7 et #8 attendent un besoin réel.

## 1. Veille pendant la restauration depuis l'Historique

La restauration envoie un `PUT` (`net_put`, `main.c:2615`) hors de `awake_transfer`. Un `PUT` coupé ne perd rien (`If-Match`, rien n'est écrit sur la 3DS), mais l'utilisateur doit recommencer.

- `aptSetSleepAllowed(false)` avant `net_put`, `aptSetSleepAllowed(true)` après.
- Test : seulement sur la console (fermer l'écran pendant une restauration).
- CHANGELOG.

## 2. Compléter `docs/design.md` §2

`test_server.py` est déjà un contrat exécuté contre `server.py`, le serveur local du PC (`client/server_test.go`) et un serveur déployé (`NDSSYNC_URL`). Une description OpenAPI serait une quatrième copie que rien ne vérifie. À la place, écrire ce qui manque :

- `GET /saves` renvoie aussi `version` et `age` (`server.py:126`).
- Chaque entrée de l'historique a aussi `code` et `age`.
- `X-Client` accepte tout `[a-z0-9]{1,16}` (`server.py:25`), pas seulement `3ds` et `pc`.

## 3. Compression gzip des téléchargements

Seulement le sens serveur → client. L'envoi compressé est rejeté pour l'instant : un ancien serveur ignore `Content-Encoding`, garde les octets gzip comme Version avec leur Hash, et les autres appareils écrivent ces octets sur une vraie save.

Ce qui ne change pas :
- **PC** : `http.DefaultTransport` demande gzip et décompresse seul. Les anciennes versions en profitent aussi.
- **Android** : `HttpURLConnection` fait de même sur l'appareil.
- **Caddy** : transmet `Accept-Encoding` et `Content-Encoding`. Ne pas ajouter `encode` (il réécrit l'ETag).
- **Hash et limites** : les Versions restent brutes sur le disque, le Hash est celui de la save brute, `MAX_SIZE` ne concerne que le `PUT`.

Étapes :
1. `server/server.py`, `do_GET` (`:164-165`) : si `gzip` est dans `Accept-Encoding`, envoyer `gzip.compress(body, mtime=0)` avec `Content-Encoding: gzip` et `Vary: Accept-Encoding`. ETag inchangé.
2. `client/server.go`, `get()` : la même chose avec `compress/gzip`. Obligatoire : `server_test.go` lance `test_server.py` contre ce serveur, et la 3DS lui parle sur le réseau local.
3. `3ds/source/net.c`, `request()` : `CURLOPT_ACCEPT_ENCODING "gzip"` quand il y a un jeton. zlib est déjà lié (`Makefile:69`, `-lz`).
4. **Piège 3DS** : `receive()` (`net.c:55-73`) dimensionne le buffer avec `Content-Length`, qui devient la taille compressée. Le buffer grandirait par pas de 16 Ko et fragmenterait le tas d'une Old 3DS. Ajouter `net_get_save(url, token, expected, ...)` qui alloue `expected + 1` dès le départ, et l'appeler aux trois téléchargements de save (`main.c` ~1022, ~1239, ~2581) avec la taille de la liste du serveur.

Tests :
- `test_server.py` : `test_download_gzip` (corps décompressé identique, `Content-Encoding`, ETag) sur `/saves/<code>` et `/history/<version>` ; sans `Accept-Encoding`, pas de compression (comportement d'une ancienne app 3DS).
- Go : rien de nouveau, le contrat couvre le serveur local.
- 3DS : sur la console seulement (save DS de 512 Ko, archive `3DSA-` de 16 Mio sur Old 3DS, via Caddy et via le serveur local).

À mesurer avant : le gain réel sur `data/*/*.sav` (une save DS vierge de 512 Ko tient en moins de 1 Ko).

Docs : `design.md` §2 et §4, CHANGELOG. Pas d'ADR (négocié, réversible, format inchangé).

## 4. Télécharger une version depuis la page PC

1. `client/setup_web.go` : un `GET version.sav?Cle=&Fichier=` après celui de `config.ini` (`:177-189`), avant la garde des `POST`. Vérifier `validKey` (`rom.go:51`) et `reVersion` (`history.go:57`), lire la version sur le serveur, vérifier son SHA-256, l'envoyer en `Content-Disposition: attachment`. Libérer `a.lock` pendant la lecture réseau, comme `:289-309`.
2. `client/assistant.html` (`:1159-1167`) : un lien de téléchargement dans chaque ligne du tableau des versions. Masquer le lien pour les clés `3DSA-` / `3DSX-` (archives, pas des saves brutes) — à confirmer.
3. Test dans `TestWebSetupHistory` : bons octets ; mauvais `Fichier` → 404.
4. Docs : `guide-pc.md` (Games, « Restore an old version »), CHANGELOG.

## 5. Scanner le QR code du PC avec la caméra de la 3DS

But : configurer la 3DS sans retirer la carte SD. La page PC affiche déjà le QR code pour Android (`api/qr`, `setup_web.go:223` ; `phonePayload`, `:430`) : adresse réseau local pour le serveur local, URL enregistrée pour un serveur Docker. Rien ne change côté PC ni serveur. Le service `cam:u` est déjà dans `3ds/app.rsf:151`.

Pourquoi pas le code court de Citrahold : il faut un nouveau point d'accès réseau non authentifié qui donne le jeton, une découverte UDP (pare-feu sur trois systèmes, ne traverse pas le réseau bridge de Docker), une protection contre la force brute, et l'utilisateur tape quand même sur la 3DS. À revoir seulement si la caméra lit mal un écran.

Étapes :
1. `3ds/source/pairing.c/.h` : `pairing_parse(text, url, un, token, tn)`, miroir de `parsePairing` (`android/.../core/Pairing.kt`) : préfixe, `&`, décodage `%XX` et `+`, schéma `http`/`https` avec hôte, jeton non vide, 255 octets max par champ (`config_t`).
2. Intégrer [quirc](https://github.com/dlbeer/quirc) (ISC, compatible MIT, utilisé par FBI) sans modification dans `3ds/source/`, version épinglée. Avertissements `-Wextra` : options par fichier, jamais d'édition de quirc. Crédit dans le README.
3. `3ds/source/qrscan.c/.h` : `qrscan_rgb565(px, w, h, out, n)` (gris → quirc), sans libctru, testable sur le PC.
4. `screen.c` : sortir la boucle de swizzle de `screen_icon` (`:128`) dans une fonction ; `screen_image()` sur une texture 512×256 pour l'aperçu caméra.
5. `main.c` : `scan_pairing_qr()` à côté de `show_pairing_qr` (`:1896`) : caméra extérieure, 400×240, RGB565, aperçu sur l'écran du haut, B ferme ; caméra toujours arrêtée en sortie, buffers effacés (ils contiennent le jeton).
6. Écran des réglages : bouton **X « Scanner le QR code »** sur les lignes Serveur et Jeton (pas de nouvelle ligne : l'écran est plein). Succès → `cfg.url`, `cfg.token`, puis `test_connection()`. L'enregistrement passe par le chemin B existant ; l'ADR 0032 gère le changement de serveur.
7. Page PC : textes de la boîte du téléphone (« téléphone ou 3DS ») et bouton QR dans « No SD card reader? ».

Textes (FR / EN, « vous ») : « Scanner le QR code » / "Scan QR code" ; « Ce n'est pas le QR code de 3dssavesync. Visez celui de la page Serveur du PC. » ; « Caméra indisponible. Entrez le serveur et le jeton avec Ⓐ. » ; « Serveur et jeton reçus. »

Tests :
- `3ds/test/test_pairing.c` : les cas de `PairingTest.kt` en valeurs littérales, plus l'aller-retour avec `pairing_payload`.
- `3ds/test/test_qrscan.c` : encoder le payload de `TestPhonePayload` avec qrcodegen, le dessiner dans une image 400×240, le relire avec `qrscan_rgb565` ; image vide → 0 ; le QR de FBI se décode mais `pairing_parse` le refuse.
- Ajouter les deux au job `tests-c` de `.github/workflows/ci.yml`.
- Sur console : luminosité et reflets de l'écran, portable, longue URL Docker, HOME et fermeture pendant le scan, Old et New 3DS.

Docs : README et README.fr.md (Quick start étape 3), `guide-3ds.md`, `guide-pc.md`, section « Scan » dans l'ADR 0030 (ou ADR 0034), CHANGELOG.

## 6. Vue en grille avec icônes (3DS)

Option `vue=grille` dans `config.ini`, la liste reste par défaut. Des petites icônes dans la liste sont rejetées : les lignes font 15 px, une icône de 14 px est illisible, et des lignes de 26 px réduisent la liste de 13 à 7 jeux.

Grille sur l'écran du haut : icônes 48 px, pas de 52×56, 7 colonnes × 3 rangées = 21 jeux (contre 13). Une barre de 4 px sous l'icône avec la couleur d'état de la liste (`dot_color`, `main.c:1277`). Le nom et les détails restent sur l'écran du bas. Pas de tactile (l'écran du haut n'est pas tactile).

Étapes :
1. `filter.c/.h` : `grid_move(cursor, count, cols, dx, dy)`, sans libctru, et ses tests (`test_filter.c`, valeurs littérales).
2. `settings.c/.h` : clé `vue` (française, comme les autres). La marge du buffer de `write_config` (`sizeof *c + 100`, `settings.c:68`) reste suffisante avec `vue=grille\n` (≈ 2146 octets sur 2156 au pire), mais elle est serrée : passer à `+128`. Tests dans `test_settings.c`.
3. `screen.c` : une seule `C3D_Tex` est partagée aujourd'hui, donc une seule icône par image. Un pool de 24 textures (192 Ko de mémoire linéaire), compteur remis à zéro dans `screen_begin`.
4. `main.c` : `game_icon()` charge l'icône une fois dans `game_t` (DS : bannière de la ROM ; 3DS, VC, extdata : SMDH), libérée dans `scan()`. `draw_game_icon` l'utilise aussi : aujourd'hui elle relit la carte SD à chaque touche. GB/GBC/GBA sans icône : une carte grise avec le système et `short_name`.
5. `draw_list_top` : `if (cfg.grid) draw_grid(top)` ; en-tête, onglets, recherche et pied communs. `move_cursor` appelle `grid_move` en mode grille.
6. Écran des réglages (plein) : **Y** sur la ligne « Ordre de la liste » bascule Liste / Grille, comme Y sur la ligne Version.

Pas de cache disque des icônes (SaveSync en a un parce qu'il charge tout au démarrage ; ici, 21 au plus à la fois). Commentaire `ponytail:` à ajouter si la première page dépasse ~1 s sur Old 3DS.

Risques : temps de chargement non mesuré (estimation 0,1–0,6 s pour la première page), mémoire sur Old 3DS avec beaucoup de jeux (~2,4 Mo de tas au pire).

Docs : `guide-3ds.md` (boutons, ligne des réglages, `config.ini`), captures `homebrew-en-3.png` et `homebrew-fr-3.png`, CHANGELOG. Pas d'ADR.

## 7. Envoi manuel d'une save depuis la page PC (sous condition)

Le profil d'émulateur personnalisé (`guide-pc.md:169`) couvre déjà les émulateurs qui sont des programmes, avec la règle de synchro, les Bases et les copies. L'envoi manuel ne sert qu'aux cas sans exécutable.

Si on le fait : l'utilisateur choisit un jeu déjà sur le serveur (la clé est connue, pas de lecture de ROM). `replaceWith(key, current, body)` refuse les clés `3DSA-`/`3DSX-`, exige que la version courante n'ait pas changé (`If-Match`) et que le fichier ait exactement sa taille (refuse les trailers d'horloge, pieds `.dsv`, bourrage `.srm`). `X-Client: manuel`. Un champ fichier copié de celui des ROM hacks (`assistant.html:505`) accepte déjà le glisser-déposer. Tests dans `history_test.go` à côté de `checkRestore`.

## 8. Archives 3DS par la carte SD (sous condition)

La limite de 16 Mio (`ARCHIVE_MAX`, `titles3ds.h:19`) vient de la mémoire de l'Old 3DS : l'archive entière est en RAM au scan, à l'envoi et au téléchargement (avec la copie de sauvegarde). Le serveur accepte 64 Mio. L'envoi incrémental ne lève pas cette limite : la 3DS doit quand même hacher toute l'archive.

Si un jeu réel dépasse 16 Mio : écrire et lire l'archive par morceaux de 64 Kio via un fichier temporaire sur la carte SD (`archive_to_file`, `file_to_archive` dans `titles3ds.c` ; `net_put_file`, `net_get_file` dans `net.c`). Mêmes octets, même protocole : compatible dans les deux sens. Remplacer le délai fixe de 60 s (`net.c:151`) par `LOW_SPEED_LIMIT/TIME` : à ~200 Kio/s, 16 Mio prennent déjà ~80 s sur Old 3DS. La limite des 100 caractères vient du format ustar (ADR 0028), pas de la mémoire.

## Questions ouvertes

1. Grille (#6) : un travail M pour un gain visuel, oui ou non ?
2. QR (#5) : aperçu caméra en direct (recommandé) ou scan à l'aveugle pour une première version ? Modifier l'ADR 0030 ou écrire l'ADR 0034 ?
3. Gzip (#3) : mesurer d'abord le gain sur un vrai dossier `data/` ?
4. Téléchargement (#4) : masquer le lien pour les archives `3DSA-`/`3DSX-` ?
5. Un utilisateur a-t-il déjà vu « larger than 16 MiB » (#8) ?
6. Un cas réel d'émulateur sans exécutable (#7) ?
