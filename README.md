# loom-games

Games for the terminal. The main one is **Loom Doom**: Doom in your terminal.

## Install Loom Doom

Linux x86-64, Arch, Debian/Ubuntu or Alpine based, with Go 1.26 or newer:

```sh
go install ubunatic.com/loom-games/cmd/loom-doom@latest && "$(go env GOPATH)/bin/loom-doom" setup
```

Then open a new terminal and run `loom-doom`.

`setup` installs the missing system packages (your package manager asks first; on Arch this
includes a system upgrade), downloads the doom1 shareware WAD, and sets up PATH and shell
completion. `loom-doom setup --dry-run` only shows the plan.

If your Go is older, prefix the `go install` command with `GOTOOLCHAIN=auto`.

### Without Go

If `go install` fails or you have no Go, download the `linux_amd64` archive from the
[releases](https://codeberg.org/ubunatic/loom-games/releases), then in the download folder:

```sh
mkdir -p ~/.local/bin
tar xzf loom-games_*_linux_amd64.tar.gz -C ~/.local/bin loom-doom
~/.local/bin/loom-doom setup
```

### Alpine and Home Assistant OS

On Alpine, including the Home Assistant OS terminal add-on, only terminal mode works:

```sh
apk add go
go install ubunatic.com/loom-games/cmd/loom-doom@latest && "$(go env GOPATH)/bin/loom-doom" setup
"$(go env GOPATH)/bin/loom-doom" --mode terminal
```

Add-on containers are rebuilt on restart or update, which can remove installed packages and files.

## More

Keys, modes and internals: [docs/LoomDoom.md](docs/LoomDoom.md).
