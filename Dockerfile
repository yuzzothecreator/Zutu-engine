# Build stage
FROM golang:1.24-bookworm AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/zutu ./cmd/zutu

# Runtime stage
FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
        ca-certificates \
        ffmpeg \
        yt-dlp \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --create-home --uid 10001 zutu

COPY --from=builder /out/zutu /usr/local/bin/zutu

USER zutu
WORKDIR /data
VOLUME ["/data"]

ENTRYPOINT ["zutu"]
CMD ["version"]
