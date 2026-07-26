// Package plugins blank-imports built-in extractors so they self-register.
package plugins

import (
	"github.com/yuzzothecreator/zutu-engine/core/extractor"
	"github.com/yuzzothecreator/zutu-engine/plugins/generic"

	// Host-specific plugins self-register in init().
	_ "github.com/yuzzothecreator/zutu-engine/plugins/instagram"
	_ "github.com/yuzzothecreator/zutu-engine/plugins/tiktok"
	_ "github.com/yuzzothecreator/zutu-engine/plugins/youtube"
)

func init() {
	// Register the catch-all last. Go does not guarantee blank-import init
	// order among sibling packages (often alphabetical), so generic must not
	// self-register in its own init().
	extractor.MustRegister(generic.New())
}
