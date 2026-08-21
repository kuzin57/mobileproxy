.PHONY: test cli desktop android android-all ios tidy

APP_ID := com.kuzin57.mobileproxy
ICON := $(CURDIR)/Icon.png
FYNE ?= $(shell go env GOPATH)/bin/fyne
APP_DIR := cmd/mobileproxy

test:
	go test ./...

cli:
	go build -o dist/mobileproxy-cli ./cmd/cli

desktop:
	go run ./cmd/mobileproxy

android:
	cd $(APP_DIR) && $(FYNE) package --os android/arm64 --appID $(APP_ID) --icon $(ICON) --name "Mobile Proxy"

android-all:
	cd $(APP_DIR) && $(FYNE) package --os android --appID $(APP_ID) --icon $(ICON) --name "Mobile Proxy"

ios:
	cd $(APP_DIR) && $(FYNE) package --os ios --appID $(APP_ID) --icon $(ICON) --name "Mobile Proxy"

iossim:
	cd $(APP_DIR) && $(FYNE) package --os iossimulator --appID $(APP_ID) --icon $(ICON) --name "Mobile Proxy"

tidy:
	go mod tidy
