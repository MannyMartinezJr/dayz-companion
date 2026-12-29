# DayZ Companion

An unofficial Chernarus map for DayZ on Windows: places, roads, trails, loot tiers, possible vehicle spawns, and your own markers saved separately for each server.

It never touches the running game. It only reads the `.DayZProfile` settings files in `Documents\DayZ` to see which server you joined last. Your markers stay on your PC in `%APPDATA%\DayZ Companion`.

When it starts, the app checks the `release` branch of this repository for a newer version, checks the download against its published SHA-256, and swaps it in. The previous version is kept as `DayZCompanion.exe.old`.

## Build

`GOOS=windows GOARCH=amd64 go build -ldflags "-H windowsgui -s -w" .` and keep `WebView2Loader.dll` beside the program.

## Credits and license

Map, loot tier and vehicle data © Bohemia Interactive a.s., adapted from [DayZ-Central-Economy](https://github.com/BohemiaInteractive/DayZ-Central-Economy) (brightened, resized and converted; roads and the plain background are traced from the map image). Everything in `web/data` is shared under the [Arma and DayZ Public License Share Alike (ADPL-SA)](https://www.bohemia.net/community/licenses/arma-and-dayz-public-license-share-alike-adpl-sa): attribution, noncommercial, Arma and DayZ only, share alike.

Place name positions from [Survival Servers' DayZ map](https://www.survivalservers.com/tools/dayz-map/). [Leaflet](https://leafletjs.com) is BSD 2-Clause.

Not affiliated with or authorized by Bohemia Interactive a.s.
