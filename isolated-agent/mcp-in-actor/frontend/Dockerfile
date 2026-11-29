FROM --platform=$BUILDPLATFORM golang:1.27.4-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS build
WORKDIR /src
COPY go.mod main.go ./
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /out/mcp-frontend .

FROM scratch
COPY --from=build /out/mcp-frontend /mcp-frontend
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/mcp-frontend"]
