# syntax=docker/dockerfile:1
# The container that hears and speaks, for a station whose owner turned speech on. compose.voice.yaml runs
# it without any network. Everything that it downloads is named with its checksum. See docs/VOICE.md.

FROM golang:1.27.5-trixie AS build
WORKDIR /src/aetherrf-speech
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN mkdir -p /aetherrf-out/lib && go build -trimpath -ldflags "-s -w" -o /aetherrf-out/aetherrf-speech . \
    && cp "$(go list -m -f '{{.Dir}}' github.com/k2-fsa/sherpa-onnx-go-linux/v2)/lib/$(uname -m)-unknown-linux-gnu/"*.so /aetherrf-out/lib/ \
    && rm -f /aetherrf-out/lib/libsherpa-onnx-cxx-api.so

FROM ubuntu:26.04 AS models
RUN apt-get update && apt-get install -y --no-install-recommends bzip2
ADD --checksum=sha256:43232c1d13013d37317163baec3135bd771a186a4356f28c889bab453bb0e891 \
    https://github.com/k2-fsa/sherpa-onnx/releases/download/asr-models/sherpa-onnx-moonshine-base-en-quantized-2026-02-27.tar.bz2 /aetherrf-models/moonshine.tar.bz2
ADD --checksum=sha256:912804855a04745fa77a30be545b3f9a5d15c4d66db00b88cbcd4921df605ac7 \
    https://github.com/k2-fsa/sherpa-onnx/releases/download/tts-models/kokoro-en-v0_19.tar.bz2 /aetherrf-models/kokoro.tar.bz2
ADD --checksum=sha256:3dfb4b759d8be032a4903a9538d128b0fda2a06ab1de6cbc2d93a97e2dd83dba \
    https://github.com/k2-fsa/sherpa-onnx/releases/download/tts-models/vits-piper-en_US-ljspeech-medium.tar.bz2 /aetherrf-models/ljspeech.tar.bz2
# espeak-ng-data has the GPL, and nothing here uses it.
RUN cd /aetherrf-models && for m in moonshine kokoro ljspeech; do \
    mkdir -p /out/$m && tar -xjf $m.tar.bz2 -C /out/$m --strip-components=1 --exclude=test_wavs --exclude=espeak-ng-data || exit 1; done

FROM ubuntu:26.04
RUN apt-get update && apt-get install -y --no-install-recommends libstdc++6 && rm -rf /var/lib/apt/lists/*
COPY --from=models /out/ /usr/share/aetherrf-speech/
ADD --checksum=sha256:8b67ae549a465eee78f92ecb74644ad90c3c58ce65f19c68baf85878a10ef73a --chmod=0644 \
    https://github.com/k2-fsa/sherpa-onnx/releases/download/tts-models/lexicon-en-us.txt /usr/share/aetherrf-speech/lexicon-en-us.txt
COPY --from=build /aetherrf-out/lib/ /usr/lib/aetherrf-speech/
COPY --from=build /aetherrf-out/aetherrf-speech /usr/bin/aetherrf-speech
ENV LD_LIBRARY_PATH=/usr/lib/aetherrf-speech
LABEL org.opencontainers.image.title=aetherrf
HEALTHCHECK --interval=30s --timeout=6s --start-period=60s --start-interval=2s CMD ["aetherrf-speech", "-check"]
ENTRYPOINT ["aetherrf-speech"]
