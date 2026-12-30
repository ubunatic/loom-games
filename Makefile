.PHONY: ⚙️ 🤖 doom-capture-canary run-doom-capture-canary  # ⚙️ = manual/once, 🤖 = managed

_prim := \033[36m
_rst  := \033[0m

BINARY  := snake
DOOM_BINARY := loom-doom
PREFIX  ?= /usr/local
DOOM_SHIM := libloomdoom.so
INTERNAL_SHIM := internal/doom/libloomdoom.so
DOOM_CAPTURE := doom-capture
INTERNAL_CAPTURE := internal/doom/doom-capture
DOOM_HELPER_SRCS := doom/shim/loomdoom_shim.c doom/capture/loomdoom_capture.c
DOOM_HELPER_HASH := internal/doom/helpers.sha256
DOOM_CAPTURE_CANARY := doom-capture-canary.bin

# Fresh-system support: chocolate-doom lives in ~/.local/bin (built by make deps
# on Arch) or /usr/games (apt); distro Go may be older than go.mod; go.work
# needs a sibling ../loom checkout.
export PATH := $(PATH):$(HOME)/.local/bin:/usr/games
export GOTOOLCHAIN ?= auto
ifeq ($(wildcard ../loom/go.mod),)
export GOWORK := off
endif

ifeq ($(OS),Windows_NT)
CANARY_LDLIBS :=
else ifeq ($(shell uname -s),Darwin)
CANARY_LDLIBS :=
else
CANARY_LDLIBS := -ldl
endif

help: 🤖  # show this help
	@grep -E '^[a-zA-Z_-]+:.*[⚙🤖].*#+' $(MAKEFILE_LIST) | \
	awk 'BEGIN {FS = ":.*#+ "}; {printf "    $(_prim)%-15s$(_rst) %s\n", $$1, $$2}'

deps: ⚙️  # fresh system (CachyOS, Ubuntu): install all dependencies, build, fetch the doom1 WAD
	./scripts/install-deps.sh
	$(MAKE) build
	test -s $(HOME)/.local/share/games/doom/doom1.wad || ./$(DOOM_BINARY) wad fetch doom1

preflight: ⚙️  # check toolchains and dependencies
	@command -v go >/dev/null || (echo "❌ go is not installed" && exit 1)

build: internal/spec/snake.yaml internal/spec/snake.schema.json doom-shim build-doom ⚙️  # build the applications
	go build -o $(BINARY) ./cmd/snake

build-doom: internal/spec/doom.yaml internal/spec/doom.schema.json internal/spec/doom-native-hud.yaml internal/spec/doom-native-hud.schema.json doom-shim ⚙️  # build loom-doom
	go build -o $(DOOM_BINARY) ./cmd/loom-doom

doom-shim: $(DOOM_SHIM) $(DOOM_CAPTURE) ⚙️  # build the local Chocolate Doom SDL2 capture shim and grab surface helper (leaves tracked copies alone)

refresh-doom-helpers: doom-shim ⚙️  # rebuild and refresh the committed embedded helpers and their C source hash
	cp $(DOOM_SHIM) $(INTERNAL_SHIM)
	cp $(DOOM_CAPTURE) $(INTERNAL_CAPTURE)
	sha256sum $(DOOM_HELPER_SRCS) > $(DOOM_HELPER_HASH)

check-doom-helpers: ⚙️  # verify committed embedded helpers match the current C sources
	@sha256sum -c --status $(DOOM_HELPER_HASH) || { echo "❌ C sources changed since committed helpers were built; run make refresh-doom-helpers"; exit 1; }

$(DOOM_SHIM): doom/shim/loomdoom_shim.c
	$(CC) -O2 -Wall -Wextra -Werror -std=c11 -shared -fPIC -o $@ $< -ldl -lrt -lpthread

$(DOOM_CAPTURE): doom/capture/loomdoom_capture.c
	$(CC) -O2 -Wall -Wextra -Werror -std=c11 -o $@ $< -ldl -lrt -lpthread

$(DOOM_CAPTURE_CANARY): doom/canary/input_capture.c
	$(CC) -O2 -Wall -Wextra -Werror -std=c11 -o $@ $< $(CANARY_LDLIBS)

doom-capture-canary: $(DOOM_CAPTURE_CANARY) ⚙️  # build the standalone SDL3 input-capture canary

run-doom-capture-canary: doom-capture-canary ⚙️  # run the canary (set SDL_VIDEODRIVER explicitly)
	./$(DOOM_CAPTURE_CANARY) $(ARGS)

internal/spec/snake.yaml: spec/snake.yaml
	cp $< $@

internal/spec/snake.schema.json: spec/schemas/snake.schema.json
	cp $< $@

internal/spec/doom.yaml: spec/doom.yaml
	cp $< $@

internal/spec/doom.schema.json: spec/schemas/doom.schema.json
	cp $< $@

internal/spec/doom-native-hud.yaml: spec/doom-native-hud.yaml
	cp $< $@

internal/spec/doom-native-hud.schema.json: spec/schemas/doom-native-hud.schema.json
	cp $< $@

run: ⚙️ build  # run the application locally
	./$(BINARY)

# run-doom-<variant>: WAD=<name|path> picks the IWAD, ARGS adds loom-doom flags.
DOOM_RUN = ./$(DOOM_BINARY) $(if $(WAD),--wad $(WAD)) $(ARGS)

need-chocolate-doom:
	@command -v chocolate-doom >/dev/null || { echo "❌ chocolate-doom is not installed (run make deps)"; exit 1; }

run-doom-choco: need-chocolate-doom build-doom ⚙️  # Doom in a native window
	$(DOOM_RUN) --engine chocolate --mode choco

run-doom-hybrid: need-chocolate-doom build-doom ⚙️  # Doom in window and terminal
	$(DOOM_RUN) --engine chocolate --mode hybrid

run-doom-terminal: need-chocolate-doom build-doom ⚙️  # Doom in the terminal (held keys: Kitty, Foot, Alacritty)
	$(DOOM_RUN) --engine chocolate --mode terminal

run-doom-capture: need-chocolate-doom build-doom ⚙️  # Doom in the terminal, input via desktop grabber
	$(DOOM_RUN) --engine chocolate --mode capture

# goom is built into loom-doom.
run-doom-goom-terminal: build-doom ⚙️  # goom in the terminal (held keys: Kitty, Foot, Alacritty)
	$(DOOM_RUN) --engine goom --mode terminal

run-doom-goom-capture: build-doom ⚙️  # goom in the terminal, input via desktop grabber
	$(DOOM_RUN) --engine goom --mode capture

install: ⚙️ build build-doom  # install to ~/go/bin (user)
	go install ./cmd/snake
	go install ./cmd/loom-doom

install-doom: ⚙️ build-doom  # install loom-doom to ~/go/bin
	go install ./cmd/loom-doom

uninstall: ⚙️  # remove installed binary from system and user paths
	rm -f $(shell which $(BINARY) 2>/dev/null) $(PREFIX)/bin/$(BINARY)

check: doom-shim check-doom-helpers ⚙️  # run static analysis and tests (GOWORK=off: catch go.mod pin drift behind a local workspace override)
	GOWORK=off go vet ./...
	GOWORK=off go test ./...

check-fast: doom-shim ⚙️  # fast local feedback loop
	go test ./...

test: ⚙️ check  # alias for check

test-install: ⚙️  # install loom-doom in clean Arch, Ubuntu and Alpine containers (VERSION=latest: the released one)
	./scripts/test-install.sh

# The newest tag comes straight from the repo, as the module proxy lags behind.
# The checksum is only skipped while the checksum server has no record at all.
install-release: ⚙️  # install the newest released loom-doom and run setup (VERSION=vX.Y.Z, SETUP_FLAGS=--dry-run)
	@cd / && export GOWORK=off GONOPROXY=ubunatic.com/loom-games && \
	version=$${VERSION:-$$(go list -m -f '{{.Version}}' ubunatic.com/loom-games@latest)} && \
	code=$$(curl -s -m 90 -o /dev/null -w '%{http_code}' https://sum.golang.org/lookup/ubunatic.com/loom-games@$$version) ; \
	if test "$$code" = 404 ; then echo "⚠️  $$version: not in the checksum server yet, installing unverified" ; export GONOSUMDB=ubunatic.com/loom-games ; fi ; \
	echo "installing loom-doom $$version" && \
	go install ubunatic.com/loom-games/cmd/loom-doom@$$version
	"$$(go env GOPATH)/bin/loom-doom" setup $(SETUP_FLAGS)

format: ⚙️  # format source code
	go fmt ./...

release: check ⚙️  # release the project using harnez
	harnez release
	git push git@github.com:ubunatic/loom-games.git main --tags # go-import reads this mirror

clean: ⚙️  # remove build artifacts
	rm -f $(BINARY) $(DOOM_BINARY) $(DOOM_SHIM) $(DOOM_CAPTURE) $(DOOM_CAPTURE_CANARY)

test-q1: 🤖  # run tests under Quota-1 enforcement
	harnez exec --quota-1 -- $(MAKE) test
