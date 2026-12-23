FROM golang:1.27.4-bookworm AS builder

WORKDIR /src

COPY go.mod ./
COPY cmd/server ./cmd/server
COPY internal/httpserver ./internal/httpserver

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /srv

COPY --from=builder /out/server /srv/server
COPY dist /srv/dist

ENV PORT=8080 \
    SITE_DIR=/srv/dist

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["/srv/server"]
