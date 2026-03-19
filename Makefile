.PHONY: build test clean install

build:
	go build -o aienv ./cmd/aienv

test:
	go test ./...

clean:
	rm -f aienv

install: build
	cp aienv $(GOPATH)/bin/ 2>/dev/null || cp aienv /usr/local/bin/
