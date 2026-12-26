#!/usr/bin/env bash
# Creates the files of a release in the folder dist: package.sh v1.1.0
set -euo pipefail
version=$1

print_licenses() {
	local line
	line=$(printf '=%.0s' {1..80})
	echo "gobjection includes these projects. The fonts have their licenses next to them, in assets."
	{
		echo "Go|$(go env GOROOT)"
		go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}|{{.Dir}}{{end}}{{end}}' . | sort -u
	} | while IFS='|' read -r project folder; do
		files=$(find "$folder" -maxdepth 2 -type f \( -path "$folder/LICENSE*" -o -path "$folder/COPYING*" \
			-o -path "$folder/NOTICE*" -o -path "$folder/licenses/*" \) | sort)
		if [ -z "$files" ]; then
			echo "$project has no license" >&2
			exit 1
		fi
		for file in $files; do
			printf '\n%s\n%s (%s)\n%s\n\n' "$line" "$project" "${file##*/}" "$line"
			cat "$file"
		done
	done
}

package() {
	export GOOS=$1 GOARCH=$2 CGO_ENABLED=0
	local folder=gobjection-$version-$3
	mkdir -p "dist/$folder"
	git archive HEAD assets examples README.md LICENSE | tar -x -C "dist/$folder"
	print_licenses > "dist/$folder/THIRD_PARTY_LICENSES.txt"
	go build -trimpath -ldflags="-s -w" -o "dist/$folder/" .
	if [ "$GOOS" = windows ]; then
		(cd dist && zip -qr "$folder.zip" "$folder")
	else
		tar -czf "dist/$folder.tar.gz" -C dist --owner=0 --group=0 --sort=name "$folder"
	fi
}

package windows amd64 windows-amd64
package linux amd64 linux-amd64
package darwin arm64 macos-arm64
