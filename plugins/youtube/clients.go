package youtube

// InnerTube client identifiers.
//
// These "API keys" are NOT private credentials. They are public client IDs
// embedded in YouTube's official apps and web player, and are widely used by
// open-source tools (yt-dlp, NewPipe, etc.). GitHub secret scanning may flag
// them as Google API keys — that is a false positive for this use case.
//
// Do not replace these with a personal Google Cloud API key.

const (
	// publicWebInnerTubeKey is the key used by youtube.com's web client.
	publicWebInnerTubeKey = "AIzaSyAO_FJ2SlqU8Q4STEHLGCilw_Y9_11qcW8"

	// publicAndroidInnerTubeKey is the key used by the Android YouTube app client.
	publicAndroidInnerTubeKey = "AIzaSyA8eiZmM1FaDVzZvbp9BJY3rNXiuF0Hz9A"

	// publicIOSInnerTubeKey is the key used by the iOS YouTube app client.
	publicIOSInnerTubeKey = "AIzaSyB-63vPrdThhKuerbB2N_l7Kwwcxj6yUAc"
)

type innertubeClient struct {
	Name         string
	Version      string
	UserAgent    string
	APIKey       string
	ExtraContext map[string]any
}

var innertubeClients = []innertubeClient{
	{
		Name:      "ANDROID",
		Version:   "20.10.38",
		UserAgent: "com.google.android.youtube/20.10.38 (Linux; U; Android 14) gzip",
		APIKey:    publicAndroidInnerTubeKey,
		ExtraContext: map[string]any{
			"androidSdkVersion": 34,
		},
	},
	{
		Name:      "IOS",
		Version:   "20.10.4",
		UserAgent: "com.google.ios.youtube/20.10.4 (iPhone16,2; U; CPU iOS 17_7 like Mac OS X;)",
		APIKey:    publicIOSInnerTubeKey,
		ExtraContext: map[string]any{
			"deviceMake":  "Apple",
			"deviceModel": "iPhone16,2",
			"osName":      "iPhone",
			"osVersion":   "17.7.2",
		},
	},
	{
		Name:      "WEB",
		Version:   "2.20250312.00.00",
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
		APIKey:    publicWebInnerTubeKey,
	},
}
