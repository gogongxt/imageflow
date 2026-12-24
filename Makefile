VERSION ?= dev
ARCH ?= amd64
export CGO_ENABLED=0
export GOOS=linux

.PHONY: build test release image
build:
	mkdir -p dist/$(ARCH)
	GOARCH=$(ARCH) go build -tags nodynamic -trimpath -ldflags '-s -w -X main.version=$(VERSION)' -o dist/$(ARCH)/imageflow ./cmd/imageflow

test:
	go mod verify
	go vet -tags nodynamic ./...
	go test -tags nodynamic ./...

release:
	$(MAKE) build ARCH=amd64
	$(MAKE) build ARCH=arm64
	bash deploy/notices.sh > dist/NOTICE
	for arch in amd64 arm64; do tar czf dist/imageflow-linux-$$arch.tar.gz LICENSE -C dist NOTICE -C $$arch imageflow || exit 1; done

image: release
	docker build --platform linux/$(ARCH) -t imageflow:$(VERSION) .
