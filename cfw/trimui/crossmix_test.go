package trimui

import "testing"

func TestCrossMixGBASaveDirectory(t *testing.T) {
	dirs := SaveDirectories["gba"]
	if len(dirs) == 0 || dirs[0] != "GBA/mGBA" {
		t.Fatalf("gba saves = %v, want GBA/mGBA first", dirs)
	}
}

func TestCrossMixBIOSDirectory(t *testing.T) {
	t.Setenv("BASE_PATH", "/sd")
	if got := GetBIOSDirectory(); got != "/sd/BIOS" {
		t.Fatalf("BIOS directory = %q, want /sd/BIOS", got)
	}
}

func TestPSPSavesAreNotSynced(t *testing.T) {
	if len(SaveDirectories["psp"]) != 0 {
		t.Fatalf("psp saves = %v, want none", SaveDirectories["psp"])
	}
}
