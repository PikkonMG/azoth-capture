# AppRun hook. appimage.sh rewrote "/usr" to "././" inside the bundled WebKit
# libraries, so WebKit finds its helper programs relative to the current
# folder. Starting in the AppDir's usr folder points those paths at the copies
# inside the AppImage.
cd "$APPDIR/usr"
