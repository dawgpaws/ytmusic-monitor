# Stage 1: Build
FROM golang:1.24-bookworm AS builder

RUN apt-get update && apt-get install -y git && rm -rf /var/lib/apt/lists/*

# Set the working directory inside the container
WORKDIR /app

# Copy the Go modules manifests
COPY go.mod go.sum ./

# Download Go modules
RUN go mod download

# Copy the source code into the container
COPY . .

RUN go build -o ytmusic-monitor main.go

# Stage 2: Runtime
FROM debian:bookworm-slim

# Install yt-dlp and ffmpeg
RUN apt-get update && apt-get install -y wget ffmpeg

RUN wget -O /usr/local/bin/yt-dlp https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp \
  && chmod a+rx /usr/local/bin/yt-dlp


WORKDIR /app
COPY --from=builder /app/ytmusic-monitor /app/ytmusic-monitor
RUN chmod +x ./ytmusic-monitor
COPY cookies.txt .

VOLUME ["/app/downloads"]

EXPOSE 2112

CMD ["/app/ytmusic-monitor"]