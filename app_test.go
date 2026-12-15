package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Inside an AppImage the app's files go beside the .AppImage file, not into
// the read-only mount that holds the executable.
func TestAppDirIsBesideTheAppImage(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(appImageEnv, filepath.Join(dir, "AzothCapture-x86_64.AppImage"))
	if got := (&App{}).appDir(); got != dir {
		t.Errorf("appDir = %q, want %q", got, dir)
	}
}

// Without an AppImage the app's files go beside the executable.
func TestAppDirIsBesideTheExecutable(t *testing.T) {
	t.Setenv(appImageEnv, "")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := (&App{}).appDir(), filepath.Dir(exe); got != want {
		t.Errorf("appDir = %q, want %q", got, want)
	}
}
