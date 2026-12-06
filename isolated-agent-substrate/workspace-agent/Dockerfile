# Build a static binary with the Go toolchain for the target platform. The
# build stage runs natively and cross-compiles, so multi-platform builds are fast.
FROM --platform=$BUILDPLATFORM golang:1.25.14-bookworm@sha256:3b4a11519ad929d1e1d261a12cff056f0c85b735253d7d861346b9c6f8b36437 AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -mod=readonly -trimpath -ldflags=-s -o /out/workspace-agent .

# Run it on a minimal base: no shell, package manager, or toolchain.
FROM gcr.io/distroless/static-debian12@sha256:d75cdd72874d4790092fcb1b058493ecf6bb5bf2b2b897045b00ff01d91843f2
COPY --from=build /out/workspace-agent /workspace-agent
USER 1000:500
EXPOSE 8080
ENTRYPOINT ["/workspace-agent"]
