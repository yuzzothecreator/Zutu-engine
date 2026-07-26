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
		log.Fatal("usage: download <url>")
	}

	eng, err := zutu.New(
		engine.WithOutputDir("./downloads"),
		engine.WithWorkers(4),
	)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	info, err := eng.Analyze(ctx, os.Args[1])
	if err != nil {
		log.Fatal(err)
	}

	res, err := eng.Download(ctx, info)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("downloaded %s (%d bytes)\n", res.Path, res.Bytes)
}
