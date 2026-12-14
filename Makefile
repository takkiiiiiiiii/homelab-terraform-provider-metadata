VERSION := 0.1.0
PROVIDER := terraform-provider-metadata
.PHONY: build check dist
build:
	go build -o bin/$(PROVIDER) .
check:
	test -z "$$(gofmt -l main.go internal)"
	terraform fmt -check -recursive examples
	go vet ./...
	go test ./...
	go test -race ./...
	go build ./...
dist:
	@set -e; for target in darwin/arm64 linux/amd64 linux/arm64; do \
		os=$${target%/*}; arch=$${target#*/}; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath \
		-o bin/mirror/homelab.internal/takkiiiiiiiii/metadata/$(VERSION)/$${os}_$${arch}/$(PROVIDER)_v$(VERSION) .; \
	done

.PHONY: print-version
print-version:
	@printf '%s\n' '$(VERSION)'
