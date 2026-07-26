# Architecture

Zutu Engine follows clean architecture boundaries:

1. **Domain (`core/media`)** — media models with no I/O
2. **Ports (`core/*/interfaces`)** — Extractor, Downloader, Processor, Storage
3. **Adapters (`plugins/*`, `core/downloader`, `core/processor`, `core/storage`)** — concrete implementations
4. **Application (`engine`)** — orchestration, lifecycle, timeouts
5. **Interface adapters (`cmd/zutu`)** — CLI using the engine API

## Data flow

1. Validate URL (`pkg/utils`)
2. Resolve extractor via registry
3. Extract `media.Info` (metadata + formats)
4. Select format (`BestFormat` / `AudioFormat` / explicit ID)
5. Download with resume/retry/progress
6. Optional FFmpeg transform
7. Persist via storage

## Concurrency

- Download worker pool (`core/downloader.Queue`)
- Context cancellation throughout
- Engine `Start`/`Stop` for graceful shutdown
- Per-operation timeouts from config

## Security

- http/https URL allowlist only
- Path traversal rejection (`SafeJoin`, `SafeFilename`)
- FFmpeg invoked via `exec.CommandContext` argv arrays (never shell)
- Argument sanitization strips metacharacters from codec/format tokens
