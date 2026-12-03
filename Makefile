.PHONY: build build-darwin-arm64 build-darwin-amd64 build-linux-amd64 build-linux-arm64

build: build-darwin-arm64 build-darwin-amd64 build-linux-amd64 build-linux-arm64

build-darwin-arm64:
	mkdir -p dist
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -o dist/skyspace-darwin-arm64 .

build-darwin-amd64:
	mkdir -p dist
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -o dist/skyspace-darwin-amd64 .

build-linux-amd64:
	mkdir -p dist
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o dist/skyspace-linux-amd64 .

build-linux-arm64:
	mkdir -p dist
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o dist/skyspace-linux-arm64 .
