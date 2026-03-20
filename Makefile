.PHONY: build test clean install fmt vet lint cover

build:
	go build -o aienv ./cmd/aienv

test:
	go test ./...

fmt:
	gofmt -w .

vet:
	go vet ./...

lint: fmt vet

cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -1
	@rm -f coverage.out

clean:
	rm -f aienv coverage.out
	rm -rf .aienv/

install: build
	cp aienv $(GOPATH)/bin/ 2>/dev/null || cp aienv ~/.local/bin/ 2>/dev/null || cp aienv /usr/local/bin/
