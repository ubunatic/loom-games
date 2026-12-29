package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"ubunatic.com/goself"
	"ubunatic.com/loom-games/internal/doom"
	"ubunatic.com/loom-games/internal/setup"
	"ubunatic.com/loom-games/internal/spec"
)

// setupCommand prepares a fresh desktop after `go install`.
func setupCommand(root *cobra.Command, out io.Writer) *cobra.Command {
	var yes, dryRun, noPackages, noWAD, noShell bool
	cmd := &cobra.Command{Use: "setup", Short: "Install system packages, the doom1 shareware WAD, PATH and shell completion", Args: cobra.NoArgs}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "do not ask before installing packages")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "only show what would be done")
	cmd.Flags().BoolVar(&noPackages, "no-packages", false, "skip system packages")
	cmd.Flags().BoolVar(&noWAD, "no-wad", false, "skip the WAD download")
	cmd.Flags().BoolVar(&noShell, "no-shell", false, "leave PATH and shell completion alone")
	cmd.RunE = func(*cobra.Command, []string) error {
		family, familyErr := hostFamily()
		if !noPackages {
			if familyErr != nil {
				return familyErr
			}
			if err := installPackages(out, family, yes, dryRun); err != nil {
				return err
			}
		}
		if !noWAD {
			if err := installWAD(out, dryRun); err != nil {
				return err
			}
		}
		if !noShell {
			if err := installShell(root, out, dryRun); err != nil {
				return err
			}
		}
		if !dryRun {
			start := "loom-doom"
			if family == setup.Alpine {
				start = "loom-doom --mode terminal"
			}
			fmt.Fprintln(out, "Done. Start the game with:", start)
		}
		return nil
	}
	return cmd
}

func hostFamily() (setup.Family, error) {
	file, err := os.Open("/etc/os-release")
	if err != nil {
		return "", err
	}
	defer file.Close()
	return setup.DetectFamily(file)
}

func installPackages(out io.Writer, family setup.Family, yes, dryRun bool) error {
	system := setup.Host(os.Stdin, out, os.Stderr)
	commands, err := system.Commands(family, yes)
	if err != nil {
		return err
	}
	if len(commands) == 0 {
		fmt.Fprintln(out, "packages: nothing to install")
	}
	for _, command := range commands {
		fmt.Fprintln(out, "packages:", strings.Join(command, " "))
		if dryRun {
			continue
		}
		if err := system.Run(command[0], command[1:]...); err != nil {
			return fmt.Errorf("%s: %w", strings.Join(command, " "), err)
		}
	}
	return nil
}

func installWAD(out io.Writer, dryRun bool) error {
	loaded, err := spec.LoadDoomSpec()
	if err != nil {
		return err
	}
	if name, path, ok := doom.FindDefaultIWAD(loaded.IWADs); ok {
		fmt.Fprintf(out, "wad: found %s at %s\n", name, path)
		return nil
	}
	for _, entry := range loaded.IWADs {
		if entry.Name != "doom1" {
			continue
		}
		fmt.Fprintln(out, "wad: downloading the doom1 shareware WAD")
		if dryRun {
			return nil
		}
		_, err := doom.FetchIWAD(entry, http.DefaultClient, filepath.Join(os.Getenv("HOME"), ".local", "share", "games", "doom"))
		return err
	}
	return fmt.Errorf("the spec has no doom1 WAD")
}

func installShell(root *cobra.Command, out io.Writer, dryRun bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	shell, err := goself.NewShellSetup(goself.ShellConfig{
		Owner:   root.Name(),
		PathDir: filepath.Dir(exe),
		Completions: []goself.Completion{{Command: root.Name(), Script: func(sh goself.Shell) ([]byte, error) {
			var script strings.Builder
			var err error
			switch sh {
			case goself.ShellBash:
				err = root.GenBashCompletionV2(&script, true)
			case goself.ShellZsh:
				err = root.GenZshCompletion(&script)
			case goself.ShellFish:
				err = root.GenFishCompletion(&script, true)
			default:
				err = fmt.Errorf("no completion for %s", sh)
			}
			return []byte(script.String()), err
		}}},
	})
	if err != nil {
		return err
	}
	if dryRun {
		for _, check := range shell.Checks() {
			fmt.Fprintf(out, "shell: %+v\n", check)
		}
		return nil
	}
	result, err := shell.Apply()
	if err != nil {
		return err
	}
	for _, change := range result.Changes {
		fmt.Fprintf(out, "shell: %s %s\n", change.Action, change.Path)
	}
	if result.PathMissing {
		fmt.Fprintln(out, "shell: open a new terminal to pick up the new PATH")
	}
	return nil
}
