.DEFAULT_GOAL := test

.PHONY: test
test: ## go vet and go test (the folder rule on this machine; Windows is only a fake environment)
	go vet ./...
	go test ./...

.PHONY: test-linux
test-linux: ## The same on real Linux, in a container (needs podman)
	podman run --rm -v "$(CURDIR)":/src:ro,Z -w /src -e GOFLAGS=-buildvcs=false docker.io/library/golang:1.25 go test ./...
