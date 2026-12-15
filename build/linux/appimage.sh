#!/usr/bin/env bash
# Packs build/bin/AzothCapture into build/bin/AzothCapture-x86_64.AppImage.
# Run it after `wails build -platform linux/amd64 -tags webkit2_41`, on the
# oldest distribution the AppImage must start on: the AppImage uses that
# system's glibc as its minimum.
set -euo pipefail

readonly LINUXDEPLOY_URL="https://github.com/linuxdeploy/linuxdeploy/releases/download/1-alpha-20251107-1/linuxdeploy-x86_64.AppImage"
readonly LINUXDEPLOY_SHA256="c20cd71e3a4e3b80c3483cef793cda3f4e990aca14014d23c544ca3ce1270b4d"
readonly GTK_PLUGIN_URL="https://raw.githubusercontent.com/linuxdeploy/linuxdeploy-plugin-gtk/7a3fbc31a9e5075073ff8790f26effbac5f84453/linuxdeploy-plugin-gtk.sh"
readonly GTK_PLUGIN_SHA256="b0f4cbc684a0103a9651f0955b635eaea0096b3a66c0f5a2c2aa337960375171"
# The runtime is the start-up program at the front of every AppImage.
readonly RUNTIME_URL="https://github.com/AppImage/type2-runtime/releases/download/20251108/runtime-x86_64"
readonly RUNTIME_SHA256="2fca8b443c92510f1483a883f60061ad09b46b978b2631c807cd873a47ec260d"

# WebKit starts these helper programs from a folder compiled into its library.
readonly WEBKIT_DIR="/usr/lib/x86_64-linux-gnu/webkit2gtk-4.1"
readonly WEBKIT_HELPERS=(WebKitNetworkProcess WebKitWebProcess injected-bundle/libwebkit2gtkinjectedbundle.so)

readonly APP_NAME="AzothCapture"
readonly ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
readonly BIN_DIR="$ROOT/build/bin"
readonly LINUX_DIR="$ROOT/build/linux"
readonly OUTPUT_FILE="$BIN_DIR/$APP_NAME-x86_64.AppImage"

TOOLS_DIR="$(mktemp -d)"
APP_DIR="$(mktemp -d)"
readonly TOOLS_DIR APP_DIR

# fetch downloads url to the tools folder as name and stops if its SHA-256
# is not the pinned one.
fetch() {
	local url="$1" sha256="$2" name="$3"
	curl -fsSL --retry 3 -o "$TOOLS_DIR/$name" "$url"
	echo "$sha256  $TOOLS_DIR/$name" | sha256sum -c -
	chmod +x "$TOOLS_DIR/$name"
}

fetch "$LINUXDEPLOY_URL" "$LINUXDEPLOY_SHA256" linuxdeploy
fetch "$GTK_PLUGIN_URL" "$GTK_PLUGIN_SHA256" linuxdeploy-plugin-gtk.sh
fetch "$RUNTIME_URL" "$RUNTIME_SHA256" runtime-x86_64

# Build machines and containers often have no FUSE to mount the tool AppImage.
export APPIMAGE_EXTRACT_AND_RUN=1
export DEPLOY_GTK_VERSION=3
export PATH="$TOOLS_DIR:$PATH"
# Without this, the AppImage output plugin downloads an unpinned runtime.
export LDAI_RUNTIME_FILE="$TOOLS_DIR/runtime-x86_64"

for helper in "${WEBKIT_HELPERS[@]}"; do
	install -D "$WEBKIT_DIR/$helper" "$APP_DIR$WEBKIT_DIR/$helper"
done
install -D -m 0644 "$LINUX_DIR/apprun-webkit.sh" "$APP_DIR/apprun-hooks/apprun-webkit.sh"

linuxdeploy --appdir "$APP_DIR" \
	--executable "$BIN_DIR/$APP_NAME" \
	--desktop-file "$LINUX_DIR/$APP_NAME.desktop" \
	--icon-file "$ROOT/build/appicon.png" --icon-filename "$APP_NAME" \
	--deploy-deps-only "$APP_DIR$WEBKIT_DIR" \
	--plugin gtk

# "/usr" and "././" have the same length, so the libraries keep their layout.
# See apprun-webkit.sh for how the relative paths resolve.
find "$APP_DIR/usr/lib" -name 'libwebkit*' -type f -exec sed -i 's|/usr|././|g' {} +

OUTPUT="$OUTPUT_FILE" linuxdeploy --appdir "$APP_DIR" --output appimage
echo "Built $OUTPUT_FILE"
