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

## Phase 5 — Production ✅

- Docker, Makefile, GoReleaser, CI, docs

## Next

- [ ] Playlist / batch jobs
- [ ] HLS/DASH adaptive streaming client
- [ ] Native YouTube client (no yt-dlp dependency)
- [ ] Metrics and OpenTelemetry hooks
- [ ] Official language SDKs wrapping the engine
