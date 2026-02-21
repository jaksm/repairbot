.PHONY: build-server build-client build-pi build-mac build-all run-server run-client

build-server:
	go build -o bin/repairbot-server ./cmd/server

build-client:
	go build -o bin/repairbot-client ./cmd/client

build-pi:
	GOOS=linux GOARCH=arm64 go build -o bin/repairbot-client-linux-arm64 ./cmd/client

build-mac:
	GOOS=darwin GOARCH=arm64 go build -o bin/repairbot-client-darwin-arm64 ./cmd/client

build-all: build-server build-client build-pi build-mac

run-server:
	REPAIRBOT_TOKEN=test go run ./cmd/server

run-client:
	REPAIRBOT_TOKEN=test REPAIRBOT_SERVER=localhost go run ./cmd/client
