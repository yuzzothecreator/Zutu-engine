# Native platform downloads

Zutu Engine extracts downloadable stream URLs **without yt-dlp** for major platforms.

## Fallback chain

```
URL → Native extractor → (optional) yt-dlp → oEmbed metadata
```

## YouTube

- Parses video IDs from watch / shorts / embed / youtu.be URLs
- Calls YouTube **InnerTube** `/youtubei/v1/player` using ANDROID → IOS → WEB clients
- Collects progressive + adaptive formats that expose direct `url` fields
- Skips `signatureCipher`-only formats (no JS decipher step yet)
- `BestFormat()` prefers muxed (video+audio) progressive streams

## Instagram

- Resolves shortcodes from `/p/`, `/reel/`, `/tv/`, `/reels/`
- Fetches embed + post HTML with a browser User-Agent
- Parses `og:video`, JSON-LD `VideoObject`, `_sharedData`, and `video_url` fields
- Falls back to image `display_url` for photo posts

## TikTok

- Follows `vm.tiktok.com` / `vt.tiktok.com` redirects
- Parses `__UNIVERSAL_DATA_FOR_REHYDRATION__` and `SIGI_STATE`
- Reads `playAddr`, `downloadAddr`, and `bitrateInfo` URL lists
- Attaches Referer / User-Agent headers required by TikTok CDNs

## Notes

- Platform HTML/API shapes change; yt-dlp remains a resilient optional fallback
- Adaptive YouTube tracks are listed but not automatically merged (roadmap)
- Some private / age-gated / region-locked media may still fail natively
