package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	zutu "github.com/yuzzothecreator/zutu-engine"
	"github.com/yuzzothecreator/zutu-engine/engine"

	_ "github.com/yuzzothecreator/zutu-engine/plugins"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: basic <url>")
	}
	url := os.Args[1]

	eng, err := zutu.New(engine.WithOutputDir("./downloads"))
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	info, err := eng.Analyze(ctx, url)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Title: %s\nAuthor: %s\nExtractor: %s\nFormats: %d\n",
		info.Title, info.Author, info.Extractor, len(info.Formats))
}
