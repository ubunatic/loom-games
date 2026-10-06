FROM golang:1.26-bookworm AS build

ARG LOOM_GAMES_REF=v0.1.4
ARG GONOSUMDB=ubunatic.com/loom-games

RUN GONOSUMDB="$GONOSUMDB" GOWORK=off go install \
        "ubunatic.com/loom-games/cmd/snake@${LOOM_GAMES_REF}" \
        "ubunatic.com/loom-games/cmd/loom-doom@${LOOM_GAMES_REF}" \
    && install -D -m 0755 /go/bin/snake /out/snake \
    && install -D -m 0755 /go/bin/loom-doom /out/loom-doom

FROM debian:trixie-slim

ENV PATH="/usr/games:${PATH}"

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates chocolate-doom libSDL2-2.0-0 \
    && rm -rf /var/lib/apt/lists/*

COPY --from=build /out/snake /usr/local/bin/snake
COPY --from=build /out/loom-doom /usr/local/bin/loom-doom

RUN snake --help >/dev/null \
    && loom-doom --help >/dev/null \
    && test -x /usr/games/chocolate-doom \
    && loom-doom wad fetch doom1 \
    && test -s /root/.local/share/games/doom/doom1.wad \
    && loom-doom wad list | grep -F '/root/.local/share/games/doom/doom1.wad'

CMD ["bash"]
