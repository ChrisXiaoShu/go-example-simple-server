######################################################
## Builder Image                                    ##
######################################################
FROM public.ecr.aws/docker/library/golang:1.25.0-alpine3.22 AS builder

ENV CGO_ENABLED=0

WORKDIR /app

## copy and download dependencies
COPY go.mod go.sum ./
RUN go mod download


COPY . .

# hadolint ignore=DL3018
RUN <<__EOF__
    set -e

    go build -ldflags "-w -s" -o server ./cmd/server
__EOF__


######################################################
## Final Image                                      ##
######################################################
FROM public.ecr.aws/docker/library/alpine:3.20

EXPOSE 8090

RUN <<__EOF__
    set -e
    apk update
    apk add --no-cache aws-cli
    # -s SHELL Login shell
    # -u UID   User id
    # -D       Don't assign a password
    adduser -u 1024 -s /bin/sh -D xrspace
__EOF__

WORKDIR /app

COPY --from=builder /app/server /app

## [TFI-95] downgrade the permission
USER xrspace
WORKDIR /home/xrspace

ENTRYPOINT ["/app/server"]
