# DayZ Companion

An unofficial Chernarus map for DayZ on Windows: places, roads, trails, rivers and ponds, loot tiers, possible vehicle spawns, animal areas, and your own markers saved separately for each server.

If you switch on "Read signs while I play", the app looks at the DayZ window every couple of seconds, reads town signs and trail posts, and moves your dot. It copies the picture from the screen like a screenshot tool, only while DayZ is in front. Pictures stay in memory and are never saved or sent.

It never opens the game's process, memory or files. Besides the screen, it only reads the `.DayZProfile` settings files in `Documents\DayZ` to see which server you joined last. Your markers stay on your PC in `%APPDATA%\DayZ Companion`.

When it starts, the app checks the `release` branch of this repository for a newer version, checks the download against its published SHA-256, and swaps it in. The previous version is kept as `DayZCompanion.exe.old`.

## Extra lines

"Load extra lines file" under "Show on map" adds roads, trail pieces, power lines, streams and pond outlines from a JSON file of your own (`{"kind":"extra lines","lines":{"power":[[[x,z],[x,z]]]}}`). It is kept beside your markers, so updates leave it alone.

## Build

`GOOS=windows GOARCH=amd64 go build -ldflags "-H windowsgui -s -w" .` and keep `WebView2Loader.dll` beside the program.

The icon is drawn by `tools/build_icon.py`, which also says how to rebuild `rsrc_windows_amd64.syso` after changing it.

## Credits and license

Map, loot tier, vehicle and animal data © Bohemia Interactive a.s., adapted from [DayZ-Central-Economy](https://github.com/BohemiaInteractive/DayZ-Central-Economy) (brightened, resized and converted; roads, tracks and the plain background are traced from the map image, footpaths and railway are joined up from the published object positions, rivers and ponds are traced from the published water layer and map image, and the lines were checked by comparing with [iZurvive](https://www.izurvive.com); which trail has which color follows that comparison, and its map is not included). Everything in `web/data` is shared under the [Arma and DayZ Public License Share Alike (ADPL-SA)](https://www.bohemia.net/community/licenses/arma-and-dayz-public-license-share-alike-adpl-sa): attribution, noncommercial, Arma and DayZ only, share alike.

Place name positions from [Survival Servers' DayZ map](https://www.survivalservers.com/tools/dayz-map/). Sign reading uses [Tesseract](https://github.com/tesseract-ocr/tesseract) and its Russian data through [gogosseract](https://github.com/danlock/gogosseract), all Apache 2.0. [Leaflet](https://leafletjs.com) is BSD 2-Clause.

Not affiliated with or authorized by Bohemia Interactive a.s.
