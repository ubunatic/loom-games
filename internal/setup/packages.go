// Package setup installs what loom-doom needs from the distribution.
package setup

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
)

// System runs the host commands. The zero value is not usable; see Host.
type System struct {
	// Succeeds runs a query and reports whether it exited with status 0.
	Succeeds func(name string, args ...string) bool
	// Run runs a command attached to the user's terminal.
	Run  func(name string, args ...string) error
	Root bool
}

// Host is the running machine.
func Host(stdin io.Reader, stdout, stderr io.Writer) System {
	return System{
		Succeeds: func(name string, args ...string) bool { return exec.Command(name, args...).Run() == nil },
		Run: func(name string, args ...string) error {
			cmd := exec.Command(name, args...)
			cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
			return cmd.Run()
		},
		Root: os.Geteuid() == 0,
	}
}

// Family is a group of distributions sharing a package manager.
type Family string

const (
	Arch   Family = "arch"
	Debian Family = "debian"
	// Alpine uses musl, which cannot run the glibc capture helper, so only
	// terminal mode works there.
	Alpine Family = "alpine"
)

// ErrUnknownDistro means the packages have to be installed by hand.
var ErrUnknownDistro = errors.New("unsupported distribution (only Arch, Debian/Ubuntu and Alpine based ones): install SDL3 or SDL2 and a General MIDI .sf2 SoundFont yourself")

// DetectFamily reads the contents of /etc/os-release.
func DetectFamily(osRelease io.Reader) (Family, error) {
	var ids []string
	scanner := bufio.NewScanner(osRelease)
	for scanner.Scan() {
		key, value, _ := strings.Cut(scanner.Text(), "=")
		if key == "ID" || key == "ID_LIKE" {
			ids = append(ids, strings.Fields(strings.Trim(value, `"'`))...)
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	switch {
	case slices.Contains(ids, "arch"):
		return Arch, nil
	case slices.Contains(ids, "debian"), slices.Contains(ids, "ubuntu"):
		return Debian, nil
	case slices.Contains(ids, "alpine"):
		return Alpine, nil
	}
	return "", ErrUnknownDistro
}

// Commands returns the commands that install what is missing, or none. SDL is
// used by the capture mode's input surface, the SoundFont by goom's music.
// assumeYes skips the package manager's own confirmation.
func (s System) Commands(family Family, assumeYes bool) ([][]string, error) {
	var commands [][]string
	switch family {
	case Arch:
		var missing []string
		for _, pkg := range []string{"sdl3", "sdl2-compat", "soundfont-fluid"} {
			// -T also accepts a package that only provides the name.
			if !s.Succeeds("pacman", "-T", pkg) {
				missing = append(missing, pkg)
			}
		}
		if len(missing) > 0 {
			// Arch does not support installing without a system upgrade.
			install := []string{"pacman", "-Syu", "--needed"}
			if assumeYes {
				install = append(install, "--noconfirm")
			}
			commands = append(commands, append(install, missing...))
		}
	case Debian:
		installed := func(pkg string) bool { return s.Succeeds("dpkg", "-L", pkg) }
		var missing []string
		for _, pkg := range []string{"libsdl2-2.0-0", "fluid-soundfont-gm"} {
			if !installed(pkg) {
				missing = append(missing, pkg)
			}
		}
		// SDL3 is optional (capture mode falls back to SDL2) and missing on
		// older releases, so it is only known after the package lists are read.
		sdl3 := !installed("libsdl3-0")
		if len(missing) > 0 || (sdl3 && s.Succeeds("apt-cache", "show", "libsdl3-0")) {
			install := []string{"apt-get", "install"}
			if assumeYes {
				install = append(install, "-y")
			}
			if sdl3 && s.Succeeds("apt-cache", "show", "libsdl3-0") {
				missing = append(missing, "libsdl3-0")
			}
			commands = append(commands, []string{"apt-get", "update"}, append(install, missing...))
		}
	case Alpine:
		// No SDL: it only serves capture mode.
		if !s.Succeeds("apk", "info", "-e", "soundfont-timgm") {
			install := []string{"apk", "add"}
			if !assumeYes {
				install = append(install, "--interactive")
			}
			commands = append(commands, append(install, "-U", "soundfont-timgm"))
		}
	default:
		return nil, fmt.Errorf("unknown distribution family %q", family)
	}
	if !s.Root {
		for i := range commands {
			commands[i] = append([]string{"sudo"}, commands[i]...)
		}
	}
	return commands, nil
}
