# API overview

## Engine

```go
eng, err := engine.New(
    engine.WithOutputDir("./downloads"),
    engine.WithWorkers(4),
    engine.WithConfig(cfg),
    engine.WithLogger(log),
)
```

### Methods

| Method | Description |
|--------|-------------|
| `Analyze(ctx, url)` | Detect extractor and return `*media.Info` |
| `Download(ctx, info)` | Download best format |
| `DownloadWith(ctx, info, opts)` | Download with options/progress |
| `ExtractAudio(ctx, info, name)` | Download + FFmpeg audio extract |
| `Convert(ctx, in, out)` | FFmpeg conversion |
| `Start(ctx)` / `Stop(ctx)` | Lifecycle |

### Root façade

```go
import zutu "github.com/yuzzothecreator/zutu-engine"

eng, err := zutu.New()
```

## media.Info

Key fields: `Title`, `Author`, `Duration`, `Thumbnail`, `Kind`, `Extractor`, `Formats`.

Helpers: `BestFormat()`, `AudioFormat()`, `ToMetadata()`.
