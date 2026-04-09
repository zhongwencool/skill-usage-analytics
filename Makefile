APP=skill-usage-analytics
VERSION ?= 0.1.0-dev
LDFLAGS=-ldflags "-X github.com/zhongwencool/skill-usage-analytics/internal/app.Version=$(VERSION)"

.PHONY: test build install fmt

fmt:
	gofmt -w ./cmd ./internal

test:
	go test ./...

build:
	mkdir -p ./dist
	go build $(LDFLAGS) -o ./dist/$(APP) ./cmd/$(APP)

install:
	./scripts/install.sh

release-dry-run:
	VERSION=$(VERSION) ./scripts/release-dry-run.sh
