#!/bin/sh
# Builds Agent Kanban for Linux as a Flatpak.
#
#   build.sh                    install it for the user
#   build.sh --bundle FILE      write a single-file bundle (CI), install nothing
#
# Needs Go, flatpak-builder, and org.gnome.Sdk//51 (flatpak-builder
# installs it from Flathub with --install-deps-from).
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
app=io.github.lzhgus.AgentKanban

bundle=""
if [ "${1:-}" = "--bundle" ]; then
	bundle=${2:?usage: build.sh --bundle FILE}
	case $bundle in /*) ;; *) bundle="$PWD/$bundle" ;; esac
fi

mkdir -p "$here/build"
(cd "$root" && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o "$here/build/agent-kanban" .)

for size in 256 512; do
	if command -v magick >/dev/null; then
		magick "$root/assets/icon.png" -resize ${size}x$size "$here/build/icon-$size.png"
	elif command -v convert >/dev/null; then
		convert "$root/assets/icon.png" -resize ${size}x$size "$here/build/icon-$size.png"
	else
		python3 -c 'import sys; from PIL import Image; Image.open(sys.argv[1]).resize((int(sys.argv[3]),)*2, Image.LANCZOS).save(sys.argv[2])' \
			"$root/assets/icon.png" "$here/build/icon-$size.png" "$size"
	fi
done

cd "$here"
flatpak remote-add --user --if-not-exists flathub https://dl.flathub.org/repo/flathub.flatpakrepo
if [ -n "$bundle" ]; then
	flatpak-builder --user --force-clean --install-deps-from=flathub --disable-rofiles-fuse \
		--state-dir=build/.flatpak-builder --repo=build/repo build/app $app.yml
	flatpak build-bundle build/repo "$bundle" $app
	echo "Bundle: $bundle (install with: flatpak install --user $bundle)"
else
	flatpak-builder --user --install --force-clean --install-deps-from=flathub \
		--state-dir=build/.flatpak-builder build/app $app.yml
	echo "Installed. Run: flatpak run $app"
fi
