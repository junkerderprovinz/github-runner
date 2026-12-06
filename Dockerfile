# syntax=docker/dockerfile:1.29@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183
# Self-hosted GitHub Actions runners for several repositories in one container.
#
# A personal GitHub account can register a runner to one repository only, so
# the usual images need a container per repository. This one starts a runner
# for every repository you add, and a web interface on port 8080 shows them
# and manages the list. The runner itself and its tooling come from
# myoung34/github-runner.
#
# Stages:
#   ui:    node builds the web interface
#   build: a CGO-free Go build that embeds it
#   final: the pinned myoung34 image with the binary as its entrypoint
#
# GitHub:  https://github.com/junkerderprovinz/github-runner
# Image:   ghcr.io/junkerderprovinz/github-runner
# License: GPL-3.0 (as myoung34/github-runner)

# The web interface is the same for every architecture, so it is built once on
# the build host.
FROM --platform=$BUILDPLATFORM node:24.23.0-slim@sha256:f3690d9da7fcdea20facb2f14f08cbd0f6e442164d8b4bae44f11e850597b48f AS ui
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27@sha256:6c84d962396dfb090cedb41e7ec9e9f979888641bb159a317a2bcb11c4f99bd5 AS build
ARG TARGETOS TARGETARCH
ARG VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY web/embed.go web/
COPY --from=ui /src/web/dist web/dist
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/github-runner ./cmd/github-runner

FROM myoung34/github-runner:2.338.2-ubuntu-noble@sha256:23e3a4a1da30de5b462ad0ae13d901288e803a688075c3b9b5bb79b7148c07fa

LABEL org.opencontainers.image.title="GitHub-Runner" \
      org.opencontainers.image.description="Self-hosted GitHub Actions runners for several repositories in one container" \
      org.opencontainers.image.source="https://github.com/junkerderprovinz/github-runner" \
      org.opencontainers.image.licenses="GPL-3.0" \
      org.opencontainers.image.vendor="junkerderprovinz" \
      maintainer="junkerderprovinz"

SHELL ["/bin/bash", "-o", "pipefail", "-c"]

# The Android emulator links against X11, Qt's xcb and audio libraries even
# with -no-window. A job running as the runner user cannot install them, nor
# the iproute2 tools jobs ask for.
RUN apt-get update \
 && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
      iproute2 \
      libasound2t64 libdbus-1-3 libdrm2 libfontconfig1 libice6 libnss3 \
      libpng16-16t64 libpulse0 libsm6 libvulkan1 libx11-6 libx11-xcb1 libxcb1 \
      libxcb-cursor0 libxcb-icccm4 libxcb-image0 libxcb-keysyms1 libxcb-randr0 \
      libxcb-render-util0 libxcb-shape0 libxcb-shm0 libxcb-xfixes0 libxcb-xinerama0 \
      libxcb-xkb1 libxcomposite1 libxcursor1 libxext6 libxi6 libxkbcommon0 \
      libxkbcommon-x11-0 libxkbfile1 libxrandr2 libxrender1 libxtst6 \
 && rm -rf /var/lib/apt/lists/*

# CR is stripped so a Windows checkout cannot break the init-log banner.
COPY .github/assets/banner-raw.txt /usr/local/share/banner-raw.txt
RUN tr -d '\r' < /usr/local/share/banner-raw.txt > /usr/local/share/banner.txt

COPY rootfs/ /
COPY --from=build /out/github-runner /usr/local/bin/github-runner
RUN chmod +x /usr/local/bin/print-banner.sh

EXPOSE 8080
VOLUME /config

# Healthy while every repository has a runner listening for jobs. The service
# knows that better than a look at the process list, and the check also fails
# when the service itself hangs.
HEALTHCHECK --interval=60s --timeout=5s --start-period=120s --retries=3 \
    CMD ["/usr/local/bin/github-runner", "health"]

# dumb-init reaps what the runners leave behind. With --single-child the stop
# signal reaches only the service, which then stops the runners in order.
ENTRYPOINT ["/usr/bin/dumb-init", "--single-child", "--", "/usr/local/bin/github-runner"]
CMD []
