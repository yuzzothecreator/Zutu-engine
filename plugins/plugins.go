// Package plugins blank-imports built-in extractors so they self-register.
package plugins

import (
	// Built-in source plugins. Registry appends in import/init order —
	// register host-specific extractors before the generic fallback.
	_ "github.com/yuzzothecreator/zutu-engine/plugins/instagram"
	_ "github.com/yuzzothecreator/zutu-engine/plugins/tiktok"
	_ "github.com/yuzzothecreator/zutu-engine/plugins/youtube"
	_ "github.com/yuzzothecreator/zutu-engine/plugins/generic"
)
