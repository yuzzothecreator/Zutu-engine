# Roadmap

## Phase 1 — Foundation ✅

- Go module and package layout
- Core interfaces
- Engine façade

## Phase 2 — Core engine ✅

- Extractor registry + plugins
- Downloader with queue/workers
- Media models

## Phase 3 — Processing ✅

- FFmpeg pipeline
- Audio extraction / conversion
- Filesystem storage

## Phase 4 — CLI ✅

- `info`, `download`, `audio`, `version`

## Phase 5 — Production

- [x] Docker, Makefile, GoReleaser, CI, docs
- [x] Public release v0.1.0 (binaries + `go install`)
- [ ] Scoop / Homebrew / winget packages

## Next

- [ ] Playlist / batch jobs
- [ ] HLS/DASH adaptive streaming client + adaptive A/V merge
- [x] Native YouTube / Instagram / TikTok clients (no yt-dlp required)
- [ ] Metrics and OpenTelemetry hooks
- [ ] Official language SDKs wrapping the engine
