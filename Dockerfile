# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM golang:1.25-alpine AS build

WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

ARG TARGETOS
ARG TARGETARCH

RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} \
    go build -trimpath -ldflags="-s -w" -o /out/icd ./cmd/icd

FROM alpine:3.22

LABEL org.opencontainers.image.source="https://github.com/sawirricardo/icdcli"
LABEL org.opencontainers.image.description="WHO ICD API v2 command-line client"

RUN apk add --no-cache ca-certificates \
    && addgroup -S icd \
    && adduser -S -G icd -h /home/icd icd \
    && mkdir -p /home/icd/.cache/icdcli /work \
    && chown -R icd:icd /home/icd /work

COPY --from=build /out/icd /usr/local/bin/icd

USER icd
WORKDIR /work

ENV HOME=/home/icd

ENTRYPOINT ["icd"]
CMD ["help"]
