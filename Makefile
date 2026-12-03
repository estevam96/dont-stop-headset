APP_NAME := dont-stop-headset
VERSION ?= dev
LDFLAGS := -s -w -X dont-stop-headset/internal/version.Version=$(VERSION)

.PHONY: icons test build package-macos clean

icons:
	go run ./cmd/genicons

test:
	CGO_ENABLED=1 go test -v -race ./...

build:
	mkdir -p dist
	CGO_ENABLED=1 go build -ldflags="$(LDFLAGS)" -o dist/$(APP_NAME) ./cmd/dont-stop-headset

package-macos:
	./packaging/macos/build_macos.sh

clean:
	rm -rf dist
