# Plugin development

## Contract

```go
type Extractor interface {
    Name() string
    Supports(url string) bool
    Extract(ctx context.Context, url string) (*media.Info, error)
}
```

## Built-in extraction order

Platform plugins use:

1. **Native client** (InnerTube / HTML+JSON parsing)
2. **yt-dlp** (optional external tool)
3. **oEmbed** (metadata only)

## Steps

1. Create `plugins/mysource/mysource.go`
2. Implement `Extractor`
3. Register in `init()`:

```go
func init() {
    extractor.MustRegister(New())
}
```

4. Blank-import your package from the host app or add it to `plugins/plugins.go`
5. Register **before** the generic fallback (append order)

## Guidelines

- Prefer specific host matching in `Supports`
- Always honor `context.Context` cancellation
- Populate at least `Title` and one `Format` with a direct URL when download is supported
- Attach required download `Headers` (Referer / User-Agent) on formats when CDNs require them
- Do not invoke a shell; use argv-based `exec.CommandContext` if wrapping external tools
- Keep network I/O bounded with timeouts

## Testing

```go
func TestSupports(t *testing.T) {
    e := mysource.New()
    if !e.Supports("https://mysource.example/x") {
        t.Fatal("expected support")
    }
}
```

Live network tests (optional):

```bash
ZUTU_NET_TEST=1 go test ./plugins/youtube -run Native -count=1
```
