.PHONY: deps build test lint clean run docker release install

APP=zutu
VERSION?=0.1.0
COMMIT?=$(shell git rev-parse --short HEAD 2>NUL || echo none)
DATE?=$(shell powershell -NoProfile -Command "Get-Date -Format yyyy-MM-ddTHH:mm:ssZ" 2>NUL || date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS=-s -w -X github.com/yuzzothecreator/zutu-engine/pkg/version.Version=$(VERSION) -X github.com/yuzzothecreator/zutu-engine/pkg/version.Commit=$(COMMIT) -X github.com/yuzzothecreator/zutu-engine/pkg/version.BuildDate=$(DATE)

deps:
	go mod tidy
	go mod download

build:
	go build -ldflags "$(LDFLAGS)" -o bin/$(APP)$(shell go env GOEXE) ./cmd/zutu

install:
	go install -ldflags "$(LDFLAGS)" ./cmd/zutu

test:
	go test ./... -count=1

lint:
	go vet ./...
	go test ./... -count=1 -race

clean:
	rm -rf bin dist .zutu-tmp

run: build
	./bin/$(APP) version

docker:
	docker build -t zutu-engine:$(VERSION) .

release:
	goreleaser release --clean
