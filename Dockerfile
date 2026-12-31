# syntax=docker/dockerfile:1
# tools/image-clean recognizes the build cache of these steps by our own paths in them. The label at the
# end does the same for images.

FROM --platform=$BUILDPLATFORM golang:1.27.5-trixie AS build
ARG TARGETOS TARGETARCH VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY api/mcp ./api/mcp
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o /out/aetherrf ./cmd/aetherrf

FROM ubuntu:26.04 AS hackrf
RUN apt-get update && apt-get install -y --no-install-recommends hackrf \
    && mkdir /aetherrf-tools && cp /usr/bin/hackrf_info /usr/bin/hackrf_sweep /aetherrf-tools/

# Ubuntu has no program that receives and cannot transmit, so this one is ours.
FROM ubuntu:26.04 AS rx
RUN apt-get update && apt-get install -y --no-install-recommends gcc libc6-dev libhackrf-dev
COPY tools/aetherrf-rx /src
RUN gcc -std=c17 -D_DEFAULT_SOURCE -O2 -Wall -Wextra -Werror -o /usr/bin/aetherrf-rx /src/aetherrf-rx.c -lhackrf -lpthread

FROM rx AS rx-test
COPY tests/hackrf-tools /aetherrf-tests
LABEL org.opencontainers.image.title=aetherrf
CMD ["/aetherrf-tests/rx.sh", "/usr/bin/aetherrf-rx"]

# The same for an RTL-SDR. The package rtl-sdr has tools that write to the radio's memory.
FROM ubuntu:26.04 AS rtl
RUN apt-get update && apt-get install -y --no-install-recommends gcc libc6-dev libfftw3-dev librtlsdr-dev
COPY tools/aetherrf-rtl /src
RUN gcc -std=c17 -D_DEFAULT_SOURCE -O2 -Wall -Wextra -Werror -o /usr/bin/aetherrf-rtl /src/*.c -lrtlsdr -lfftw3f -lpthread -lm

FROM rtl AS rtl-test
COPY tests/rtl-tool /aetherrf-tests
LABEL org.opencontainers.image.title=aetherrf
CMD ["sh", "-c", "/aetherrf-tests/rtl.sh /usr/bin/aetherrf-rtl && /aetherrf-tests/net.sh /usr/bin/aetherrf-rtl"]

# Turns television into what browsers play. tools/ffmpeg/build.sh says why it is built here.
FROM ubuntu:26.04 AS ffmpeg
RUN sed -i 's/^Types: deb$/Types: deb deb-src/' /etc/apt/sources.list.d/ubuntu.sources \
    && apt-get update && apt-get install -y --no-install-recommends dpkg-dev gcc make nasm pkg-config libc6-dev libx264-dev
COPY tools/ffmpeg /aetherrf-tools
RUN mkdir /src && cd /src && apt-get source ffmpeg && cd ffmpeg-*/ && sh /aetherrf-tools/build.sh /usr/bin/ffmpeg

# Hears and speaks, in a container of its own without a network. It has C++ in it, so it is built for the
# computer that builds. The voices are not in the image: the station downloads them. See docs/VOICE.md.
FROM golang:1.27.5-trixie AS speech
WORKDIR /src/aetherrf-speech
COPY tools/aetherrf-speech/go.mod tools/aetherrf-speech/go.sum ./
RUN go mod download github.com/k2-fsa/sherpa-onnx-go/v2 github.com/k2-fsa/sherpa-onnx-go-linux/v2
COPY tools/aetherrf-speech/*.go ./
RUN mkdir -p /aetherrf-out/lib && go build -trimpath -ldflags "-s -w" -o /aetherrf-out/aetherrf-speech . \
    && cp "$(go list -m -f '{{.Dir}}' github.com/k2-fsa/sherpa-onnx-go-linux/v2)/lib/$(uname -m)-unknown-linux-gnu/"*.so /aetherrf-out/lib/ \
    && rm -f /aetherrf-out/lib/libsherpa-onnx-cxx-api.so

# Only the receive-side tools are copied. The package's hackrf_transfer can transmit and
# hackrf_spiflash can rewrite firmware, so neither is in the image.
FROM ubuntu:26.04
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates libhackrf0 libfftw3-single3 librtlsdr0 libstdc++6 libx264-165 rtl-433 \
    && rm -rf /var/lib/apt/lists/*
COPY --from=hackrf /aetherrf-tools/ /usr/bin/
COPY --from=rx /usr/bin/aetherrf-rx /usr/bin/
COPY --from=rtl /usr/bin/aetherrf-rtl /usr/bin/
COPY --from=ffmpeg /usr/bin/ffmpeg /usr/bin/
COPY --from=speech /aetherrf-out/lib/ /usr/lib/aetherrf-speech/
COPY --from=speech /aetherrf-out/aetherrf-speech /usr/bin/
COPY --from=build /out/aetherrf /usr/bin/aetherrf
COPY LICENSE /usr/share/aetherrf/LICENSE
# Copied, not mounted: see docs/DEPLOYMENT.md. The file is checked before it is used.
ARG CONFIG=deploy/aetherrf.example.yaml
COPY ${CONFIG} /etc/aetherrf/aetherrf.yaml
RUN ["aetherrf", "check-config"]
ARG VERSION=dev
LABEL org.opencontainers.image.title=aetherrf org.opencontainers.image.version=$VERSION \
    org.opencontainers.image.licenses=AGPL-3.0-only org.opencontainers.image.source=https://github.com/lithix-src/aethrf
VOLUME /var/lib/aetherrf
HEALTHCHECK --interval=30s --timeout=6s --start-period=15s CMD ["aetherrf", "health"]
ENTRYPOINT ["aetherrf"]
CMD ["serve"]
