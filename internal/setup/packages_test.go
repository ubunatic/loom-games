package setup

import (
	"slices"
	"strings"
	"testing"
)

func TestDetectFamily(t *testing.T) {
	for osRelease, want := range map[string]Family{
		"ID=cachyos\nID_LIKE=arch\n":              Arch,
		"ID=arch\n":                               Arch,
		"ID=ubuntu\nID_LIKE=debian\n":             Debian,
		"ID=linuxmint\nID_LIKE=\"ubuntu debian\"": Debian,
		"ID=alpine\nVERSION_ID=3.25.1\n":          Alpine,
		"ID=fedora\n":                             "",
	} {
		got, err := DetectFamily(strings.NewReader(osRelease))
		if got != want || (want == "") != (err != nil) {
			t.Errorf("DetectFamily(%q) = %q, %v", osRelease, got, err)
		}
	}
}

func TestCommands(t *testing.T) {
	system := func(root bool, present ...string) System {
		return System{Root: root, Succeeds: func(_ string, args ...string) bool {
			return slices.Contains(present, args[len(args)-1])
		}}
	}
	for _, tc := range []struct {
		name   string
		system System
		family Family
		yes    bool
		want   string
	}{
		{"arch complete", system(false, "sdl3", "sdl2-compat", "soundfont-fluid"), Arch, false, ""},
		{"arch missing", system(false, "sdl3"), Arch, true, "sudo pacman -Syu --needed --noconfirm sdl2-compat soundfont-fluid"},
		{"debian complete", system(false, "libsdl2-2.0-0", "fluid-soundfont-gm", "libsdl3-0"), Debian, false, ""},
		{"debian missing as root", system(true), Debian, true, "apt-get update; apt-get install -y libsdl2-2.0-0 fluid-soundfont-gm"},
		{"alpine complete", system(true, "soundfont-timgm"), Alpine, false, ""},
		{"alpine missing as root", system(true), Alpine, true, "apk add -U soundfont-timgm"},
		{"alpine asks", system(false), Alpine, false, "sudo apk add --interactive -U soundfont-timgm"},
	} {
		commands, err := tc.system.Commands(tc.family, tc.yes)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, command := range commands {
			got = append(got, strings.Join(command, " "))
		}
		if strings.Join(got, "; ") != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}
