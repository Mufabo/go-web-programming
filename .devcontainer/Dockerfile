# Development container for "Web Server Programming with Go".
#
# Go 1.27 with gopls, Delve and govulncheck, the sqlite3 command-line tool
# for looking inside the exercises' database.db files, and pandoc for
# building the EPUB. The modules of the exercises are downloaded and every
# exercise is compiled once while the image is built, so the first
# `go test` in the container is fast and works offline.
#
# The build context is the repository root (see devcontainer.json).
FROM golang:1.27-trixie

ARG USERNAME=dev
ARG USER_UID=1000
ARG USER_GID=1000

RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        git ca-certificates curl sudo less sqlite3 pandoc \
    && rm -rf /var/lib/apt/lists/*

# A non-root user for working in the container. It owns GOPATH (/go), so
# that `go install` and the module cache work without sudo.
RUN groupadd --gid "${USER_GID}" "${USERNAME}" \
    && useradd --uid "${USER_UID}" --gid "${USER_GID}" --create-home --shell /bin/bash "${USERNAME}" \
    && echo "${USERNAME} ALL=(root) NOPASSWD:ALL" > "/etc/sudoers.d/${USERNAME}" \
    && chmod 0440 "/etc/sudoers.d/${USERNAME}" \
    && chown -R "${USERNAME}:${USERNAME}" /go

USER ${USERNAME}

# Never download another toolchain: the image's Go satisfies go.mod.
ENV GOTOOLCHAIN=local

# Editor and security tools: the language server, the debugger, and the
# vulnerability checker of Chapter 7. The versions are pinned so that the
# image is the same every time it is built; raise them together with the
# Go version of the base image.
ARG GOPLS_VERSION=v0.24.0
ARG DELVE_VERSION=v1.27.2
ARG GOVULNCHECK_VERSION=v1.10.0
RUN go install "golang.org/x/tools/gopls@${GOPLS_VERSION}" \
    && go install "github.com/go-delve/delve/cmd/dlv@${DELVE_VERSION}" \
    && go install "golang.org/x/vuln/cmd/govulncheck@${GOVULNCHECK_VERSION}"

# Download the exercises' modules first, so that this layer is rebuilt only
# when go.mod or go.sum changes. The directory is created by the user and
# not by WORKDIR, so that the user owns it with every Docker builder and
# can remove it again below...
RUN mkdir -p /tmp/exercises
WORKDIR /tmp/exercises
COPY --chown=${USERNAME}:${USERNAME} exercises/go.mod exercises/go.sum ./
RUN go mod download

# ...then compile every exercise and its tests once, without running them,
# to fill the build cache (~/.cache/go-build). The pure-Go SQLite driver is
# large, and compiling it here saves a minute on the first `go test`. The
# copy is removed again, because the container works on the mounted
# repository. (Its couple of megabytes stay in the image layer of the COPY
# above; what is meant to stay is the build cache.)
COPY --chown=${USERNAME}:${USERNAME} exercises/ ./
RUN go vet ./... && go test -count=1 -run '^$' ./... > /dev/null \
    && cd / && rm -rf /tmp/exercises

WORKDIR /workspaces
