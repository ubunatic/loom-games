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
DOOM_CAPTURE_CANARY := doom-capture-canary.bin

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

preflight: ⚙️  # check toolchains and dependencies
	@command -v go >/dev/null || (echo "❌ go is not installed" && exit 1)

build: internal/spec/snake.yaml internal/spec/snake.schema.json doom-shim build-doom ⚙️  # build the applications
	go build -o $(BINARY) ./cmd/snake

build-doom: internal/spec/doom.yaml internal/spec/doom.schema.json doom-shim ⚙️  # build loom-doom
	go build -o $(DOOM_BINARY) ./cmd/loom-doom

doom-shim: $(DOOM_SHIM) $(INTERNAL_SHIM) $(DOOM_CAPTURE) $(INTERNAL_CAPTURE) ⚙️  # build the Chocolate Doom SDL2 capture shim and grab surface helper

$(DOOM_SHIM): doom/shim/loomdoom_shim.c
	$(CC) -O2 -Wall -Wextra -Werror -std=c11 -shared -fPIC -o $@ $< -ldl -lrt -lpthread

$(INTERNAL_SHIM): $(DOOM_SHIM)
	cp $< $@

$(DOOM_CAPTURE): doom/capture/loomdoom_capture.c
	$(CC) -O2 -Wall -Wextra -Werror -std=c11 -o $@ $< -ldl -lrt -lpthread

$(INTERNAL_CAPTURE): $(DOOM_CAPTURE)
	cp $< $@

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

run: ⚙️ build  # run the application locally
	./$(BINARY)

install: ⚙️ build build-doom  # install to ~/go/bin (user)
	go install ./cmd/snake
	go install ./cmd/loom-doom

install-doom: ⚙️ build-doom  # install loom-doom to ~/go/bin
	go install ./cmd/loom-doom

uninstall: ⚙️  # remove installed binary from system and user paths
	rm -f $(shell which $(BINARY) 2>/dev/null) $(PREFIX)/bin/$(BINARY)

check: doom-shim ⚙️  # run static analysis and tests (GOWORK=off: catch go.mod pin drift behind a local workspace override)
	GOWORK=off go vet ./...
	GOWORK=off go test ./...

check-fast: doom-shim ⚙️  # fast local feedback loop
	go test ./...

test: ⚙️ check  # alias for check

format: ⚙️  # format source code
	go fmt ./...

release: check ⚙️  # release the project using harnez
	harnez release

clean: ⚙️  # remove build artifacts
	rm -f $(BINARY) $(DOOM_BINARY) $(DOOM_SHIM) $(DOOM_CAPTURE) $(DOOM_CAPTURE_CANARY)

test-q1: 🤖  # run tests under Quota-1 enforcement
	harnez exec --quota-1 -- $(MAKE) test
