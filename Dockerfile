# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM golang:1.27.5-trixie AS build
ARG TARGETOS TARGETARCH VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o /out/aetherrf ./cmd/aetherrf

FROM ubuntu:26.04 AS hackrf
RUN apt-get update && apt-get install -y --no-install-recommends hackrf

# Only the receive-side tools are copied. The package's hackrf_transfer can transmit and
# hackrf_spiflash can rewrite firmware, so neither is in the image.
FROM ubuntu:26.04
RUN apt-get update \
    && apt-get install -y --no-install-recommends libhackrf0 libfftw3-single3 \
    && rm -rf /var/lib/apt/lists/*
COPY --from=hackrf /usr/bin/hackrf_info /usr/bin/hackrf_sweep /usr/bin/
COPY --from=build /out/aetherrf /usr/bin/aetherrf
# Copied, not mounted: see docs/DEPLOYMENT.md. The file is checked before it is used.
ARG CONFIG=deploy/aetherrf.example.yaml
COPY ${CONFIG} /etc/aetherrf/aetherrf.yaml
RUN ["aetherrf", "check-config"]
VOLUME /var/lib/aetherrf
HEALTHCHECK --interval=30s --timeout=6s --start-period=15s CMD ["aetherrf", "health"]
ENTRYPOINT ["aetherrf"]
CMD ["serve"]
