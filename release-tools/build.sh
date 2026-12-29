#!/bin/sh
# Builds release files. Usage: release-tools/build.sh BUILD_NUMBER "What changed" OUTPUT_FOLDER
set -eu
base=https://raw.githubusercontent.com/MannyMartinezJr/dayz-companion/release/
cd "$(dirname "$0")/.."
go vet ./... && go test ./...
mkdir -p "$3"
f=DayZCompanion-$1.exe
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -s -w -X main.build=$1 -X main.updateBase=$base" -o "$3/$f" .
sum=$(sha256sum "$3/$f" | cut -d' ' -f1)
python3 -c 'import json,sys; json.dump(dict(build=int(sys.argv[1]),file=sys.argv[2],sha256=sys.argv[3],notes=sys.argv[4]),open(sys.argv[5],"w"),indent=1)' "$1" "$f" "$sum" "$2" "$3/latest.json"
