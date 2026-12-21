FROM golang:1.22-bookworm

RUN apt-get update && apt-get install -y --no-install-recommends \
    gcc \
    libc6-dev \
    libx11-dev \
    libxrandr-dev \
    libxinerama-dev \
    libxi-dev \
    libxcursor-dev \
    libxxf86vm-dev \
    libgl1-mesa-dev \
    libasound2-dev \
    gcc-mingw-w64-x86-64 \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY . .

RUN mkdir -p /out && go get github.com/hajimehoshi/ebiten/v2@v2.8.6 golang.org/x/image@v0.20.0 && \
    go mod tidy && \
    CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /app/cmd/wtower/embed_overlay.bin ./cmd/overlay && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /out/wtower-linux-x64 ./cmd/wtower && \
    CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=x86_64-w64-mingw32-gcc go build -ldflags="-s -w -H=windowsgui" -o /app/cmd/wtower/embed_overlay.bin ./cmd/overlay && \
    CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o /out/wtower-win-x64.exe ./cmd/wtower
