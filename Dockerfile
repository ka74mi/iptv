# syntax=docker/dockerfile:1@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183
# check=error=true

FROM --platform=$BUILDPLATFORM golang:1.27-trixie@sha256:f18c3d73a184fb0582828510722e723b63a93f7188d11dd223d9be6f6880e65d AS gobuilder
ARG TARGETARCH
WORKDIR /app
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=bind,target=/app \
    <<EOF
set -eux
export CGO_ENABLED=0 GOARCH="${TARGETARCH}"
go build -ldflags="-s" -trimpath -o /bin/iptv .
go build -ldflags="-s" -trimpath -o /bin/healthcheck ./healthcheck
EOF

# tsreadex はネイティブバイナリなのでターゲットのアーキテクチャでビルドする
FROM debian:13@sha256:3cda3ca472ce45507a5109c6a3907093e24d9ae67d55954c9a07a45665dafba2 AS tsreadexbuilder

RUN <<EOF
set -eux
apt-get update
apt-get install -y --no-install-recommends \
    ca-certificates \
    g++ \
    git \
    make
EOF

ARG TSREADEX_COMMIT=a82528ccb698fcd07b4da1bb2243e63d685c34a7

WORKDIR /tsreadex
RUN <<EOF
set -eux
git init -q .
git fetch -q --depth 1 https://github.com/xtne6f/tsreadex "${TSREADEX_COMMIT}"
git checkout -q --detach FETCH_HEAD
test "$(git rev-parse HEAD)" = "${TSREADEX_COMMIT}"
EOF

RUN make LDFLAGS=-static

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=gobuilder /bin/iptv /usr/local/bin/iptv
COPY --from=gobuilder /bin/healthcheck /usr/local/bin/healthcheck
COPY --from=tsreadexbuilder /tsreadex/tsreadex /usr/local/bin/tsreadex
USER 65532:65532

EXPOSE 8080
CMD ["/usr/local/bin/iptv"]
