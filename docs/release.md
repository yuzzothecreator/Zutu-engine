# Release guide

How Zutu Engine is built and published.

## Publish a new version

```bash
# 1. Commit release notes / changes on main
git push origin main

# 2. Tag and push
git tag -a v0.1.1 -m "Zutu Engine v0.1.1"
git push origin v0.1.1
```

GitHub Actions runs tests, then GoReleaser publishes Windows/macOS/Linux binaries to GitHub Releases.

Users install with:

```bash
go install github.com/yuzzothecreator/zutu-engine/cmd/zutu@v0.1.1
```

Or download binaries from the Releases page (no Go required).

See also: [install.md](install.md)
