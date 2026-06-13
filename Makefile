.PHONY: build build-arm64 build-x86_64 run install install-arm64 install-x86_64 clean dev

# Default target
build: build-$(shell go env GOHOSTARCH)

build-arm64:
	GOOS=linux GOARCH=arm64 go build -o miniwebcfg-linux-arm64 ./cmd

build-x86_64:
	GOOS=linux GOARCH=amd64 go build -o miniwebcfg-linux-amd64 ./cmd

build-local:
	go build -o miniwebcfg ./cmd

run:
	go run ./cmd

install: build-x86_64
	sudo cp miniwebcfg-linux-amd64 /opt/miniwebcfg/miniwebcfg
	sudo cp miniwebcfg.service /etc/systemd/system/
	sudo systemctl daemon-reload

install-arm64: build-arm64
	sudo cp miniwebcfg-linux-arm64 /opt/miniwebcfg/miniwebcfg
	sudo cp miniwebcfg.service /etc/systemd/system/
	sudo systemctl daemon-reload

install-x86_64: build-x86_64
	sudo cp miniwebcfg-linux-amd64 /opt/miniwebcfg/miniwebcfg
	sudo cp miniwebcfg.service /etc/systemd/system/
	sudo systemctl daemon-reload

start:
	sudo systemctl start miniwebcfg

stop:
	sudo systemctl stop miniwebcfg

restart:
	sudo systemctl restart miniwebcfg

enable:
	sudo systemctl enable miniwebcfg

status:
	sudo systemctl status miniwebcfg

clean:
	rm -f miniwebcfg miniwebcfg-linux-arm64 miniwebcfg-linux-amd64
	go clean

dev:
	ENABLE_AUTH=false go run ./cmd
