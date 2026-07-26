# Changelog

All notable changes to Zutu Engine are documented in this file.

## [0.1.1] - 2026-07-26

### Added

- Creator credit in CLI: download/audio output, `zutu version`, and help text
- Copyright line for **Yuzzo The Creator** in LICENSE and README

### Install

```bash
go install github.com/yuzzothecreator/zutu-engine/cmd/zutu@v0.1.1
```

## [0.1.0] - 2026-07-26

First public release.

### Added

- Modular media engine with clean architecture
- CLI: `zutu <url>`, `get`/`d`, `i`, `a`, `version`
- Quality selection: `-f 720p`, `-f 1080p`, `-f <id>`, `best`, `worst`
- Native extractors for YouTube (InnerTube), Instagram, TikTok
- Optional yt-dlp fallback and oEmbed metadata fallback
- Concurrent HTTP downloader with resume, retry, and progress
- FFmpeg processor for audio extraction and conversion
- Filesystem storage with path-safe filenames
- Docker image, Makefile, GoReleaser, and GitHub Actions CI

### Install

```bash
go install github.com/yuzzothecreator/zutu-engine/cmd/zutu@v0.1.0
```

Binary archives for Linux, macOS, and Windows are attached to the GitHub Release.
