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
FROM --platform=$BUILDPLATFORM node:24.24.0-slim@sha256:57701ab7c5e907b8a28c043c4ae5dad66156fc2016bc05602f07d688cf2c0202 AS ui
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27@sha256:3e9fdd830830e9c6005d172aefd8a14aa1fd193c9975c6cb244b7810173f6d1a AS build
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

FROM myoung34/github-runner:2.339.1-ubuntu-noble@sha256:756c0a39b4df358e976857e99e64dc114726c3603620332e1029753bc9cf556d

LABEL org.opencontainers.image.title="GitHub-Runner" \
      org.opencontainers.image.description="Self-hosted GitHub Actions runners for several repositories in one container" \
      org.opencontainers.image.source="https://github.com/junkerderprovinz/github-runner" \
      org.opencontainers.image.licenses="GPL-3.0" \
      org.opencontainers.image.vendor="junkerderprovinz" \
      maintainer="junkerderprovinz"

SHELL ["/bin/bash", "-o", "pipefail", "-c"]

# The Android emulator links against X11, Qt's xcb and audio libraries even
# with -no-window. A job running as the runner user cannot install them, nor
# the iproute2 tools jobs ask for, nor file and php, which GitHub's own
# runners carry and tests of public repositories call.
RUN apt-get update \
 && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
      file iproute2 php-cli \
      libasound2t64 libdbus-1-3 libdrm2 libfontconfig1 libice6 libnss3 \
      libpng16-16t64 libpulse0 libsm6 libvulkan1 libx11-6 libx11-xcb1 libxcb1 \
      libxcb-cursor0 libxcb-icccm4 libxcb-image0 libxcb-keysyms1 libxcb-randr0 \
      libxcb-render-util0 libxcb-shape0 libxcb-shm0 libxcb-xfixes0 libxcb-xinerama0 \
      libxcb-xkb1 libxcomposite1 libxcursor1 libxext6 libxi6 libxkbcommon0 \
      libxkbcommon-x11-0 libxkbfile1 libxrandr2 libxrender1 libxtst6 \
 && rm -rf /var/lib/apt/lists/*

# The fallback runner takes jobs from public repositories. Its user has no
# sudo and is in none of the groups that reach Docker, the cache or /dev/kvm.
# It gets no extra user ids either, because the service finds what a job left
# behind by the user's id.
RUN useradd --create-home --shell /bin/bash --user-group fallback \
 && sed -i '/^fallback:/d' /etc/subuid /etc/subgid

# CR is stripped so a Windows checkout cannot break the init-log banner.
COPY .github/assets/banner-raw.txt /usr/local/share/banner-raw.txt
RUN tr -d '\r' < /usr/local/share/banner-raw.txt > /usr/local/share/banner.txt

COPY rootfs/ /
COPY --from=build /out/github-runner /usr/local/bin/github-runner
RUN chmod +x /usr/local/bin/print-banner.sh /usr/local/bin/fallback-job-started.sh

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
