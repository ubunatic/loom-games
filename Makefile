.PHONY: ⚙️ 🤖  # ⚙️ = manual/once, 🤖 = managed

_prim := \033[36m
_rst  := \033[0m

BINARY  := snake
PREFIX  ?= /usr/local
DOOM_SHIM := libloomdoom.so

help: 🤖  # show this help
	@grep -E '^[a-zA-Z_-]+:.*[⚙🤖].*#+' $(MAKEFILE_LIST) | \
	awk 'BEGIN {FS = ":.*#+ "}; {printf "    $(_prim)%-15s$(_rst) %s\n", $$1, $$2}'

preflight: ⚙️  # check toolchains and dependencies
	@command -v go >/dev/null || (echo "❌ go is not installed" && exit 1)

build: internal/spec/snake.yaml internal/spec/snake.schema.json doom-shim ⚙️  # build the binary
	go build -o $(BINARY) ./cmd/snake

doom-shim: doom/shim/loomdoom_shim.c ⚙️  # build the Chocolate Doom SDL2 capture shim
	$(CC) -O2 -Wall -Wextra -Werror -std=c11 -shared -fPIC -o $(DOOM_SHIM) $< -ldl -lrt -lpthread

internal/spec/snake.yaml: spec/snake.yaml
	cp $< $@

internal/spec/snake.schema.json: spec/schemas/snake.schema.json
	cp $< $@

run: ⚙️ build  # run the application locally
	./$(BINARY)

install: ⚙️ build  # install to ~/go/bin (user)
	go install ./cmd/snake

uninstall: ⚙️  # remove installed binary from system and user paths
	rm -f $(shell which $(BINARY) 2>/dev/null) $(PREFIX)/bin/$(BINARY)

check: ⚙️  # run static analysis and tests (GOWORK=off: catch go.mod pin drift behind a local workspace override)
	GOWORK=off go vet ./...
	GOWORK=off go test ./...

check-fast: ⚙️  # fast local feedback loop
	go test ./...

test: ⚙️ check  # alias for check

format: ⚙️  # format source code
	go fmt ./...

release: check ⚙️  # release the project using harnez
	harnez release

clean: ⚙️  # remove build artifacts
	rm -f $(BINARY) $(DOOM_SHIM)

test-q1: 🤖  # run tests under Quota-1 enforcement
	harnez exec --quota-1 -- $(MAKE) test
