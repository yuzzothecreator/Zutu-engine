# Install

## Recommended: `go install`

Requires [Go 1.24+](https://go.dev/dl/).

```bash
go install github.com/yuzzothecreator/zutu-engine/cmd/zutu@v0.1.1
```

Ensure `$(go env GOPATH)/bin` is on your `PATH`, then:

```bash
zutu version
```

To install the latest tagged release:

```bash
go install github.com/yuzzothecreator/zutu-engine/cmd/zutu@latest
```

## Binary releases

Download a prebuilt archive from:

https://github.com/yuzzothecreator/zutu-engine/releases/tag/v0.1.1

| Platform | Archive |
|----------|---------|
| Windows x64 | `zutu-engine_*_Windows_x86_64.zip` |
| macOS Intel | `zutu-engine_*_Darwin_x86_64.tar.gz` |
| macOS Apple Silicon | `zutu-engine_*_Darwin_arm64.tar.gz` |
| Linux x64 | `zutu-engine_*_Linux_x86_64.tar.gz` |
| Linux ARM64 | `zutu-engine_*_Linux_arm64.tar.gz` |

Extract and place `zutu` / `zutu.exe` somewhere on your `PATH`.

### Windows (PowerShell example)

```powershell
# After downloading + extracting the zip:
Move-Item .\zutu.exe "$env:USERPROFILE\go\bin\zutu.exe"
zutu version
```

## From source

```bash
git clone https://github.com/yuzzothecreator/zutu-engine.git
cd zutu-engine
go build -o bin/zutu ./cmd/zutu
./bin/zutu version
```

Or:

```bash
make build
```

## Coming later

- Scoop (Windows)
- Homebrew (macOS/Linux)
- winget

## Optional tools

| Tool | Needed for |
|------|------------|
| [FFmpeg](https://ffmpeg.org/) | `zutu a` audio extraction / conversion |
| [yt-dlp](https://github.com/yt-dlp/yt-dlp) | Fallback when native extractors fail |
