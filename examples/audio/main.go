package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	zutu "github.com/yuzzothecreator/zutu-engine"
	"github.com/yuzzothecreator/zutu-engine/engine"
	"github.com/yuzzothecreator/zutu-engine/pkg/config"

	_ "github.com/yuzzothecreator/zutu-engine/plugins"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: audio <url>")
	}

	cfg := config.Default()
	cfg.OutputDir = "./downloads"
	cfg.TempDir = "./.zutu-tmp"
	cfg.AllowOverwrite = true

	eng, err := zutu.New(engine.WithConfig(cfg))
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	info, err := eng.Analyze(ctx, os.Args[1])
	if err != nil {
		log.Fatal(err)
	}

	out, err := eng.ExtractAudio(ctx, info, "")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("audio saved to %s\n", out)
}
