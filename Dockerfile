# Keep in sync with the toolchain in go.mod, otherwise the build downloads that toolchain.
# The build stage runs on the build host and cross-compiles, so no emulation is needed.
FROM --platform=$BUILDPLATFORM golang:1.27.5 AS build

ARG VERSION=dev
ARG COMMIT_HASH=unknown
ARG TARGETOS
ARG TARGETARCH

WORKDIR /src
COPY . .

# The code generator runs on the build host, so only the compile step targets TARGETARCH.
RUN make generate

# Same flags as the release binaries built with the Makefile.
RUN GOOS="${TARGETOS}" GOARCH="${TARGETARCH}" \
    make compile VERSION="${VERSION}" COMMIT_HASH="${COMMIT_HASH}" OUTPUT=/fetcharr


FROM alpine:3.22.0

RUN adduser -D fetcharr

LABEL maintainer="soerenschneider"
# rsync and ssh are needed to fetch from the seedbox
RUN apk add --no-cache rsync openssh-client
COPY --from=build /fetcharr /fetcharr

USER fetcharr

ENTRYPOINT ["/fetcharr"]
