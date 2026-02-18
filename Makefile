.PHONY: setup tidy build run

setup: tidy build

tidy:
	go mod tidy
	go mod download

build:
	mkdir -p bin
	go build -trimpath -ldflags="-s -w" -o bin/wgpanel ./cmd/wgpanel

run:
	WGPANEL_LISTEN=127.0.0.1:8080 WGPANEL_DB=./wgpanel.db ./bin/wgpanel
