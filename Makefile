.PHONY: test lint build

test:
	go test -v -race ./...

lint:
	golangci-lint run

build:
	go build -o github-issue-to-markdown ./cmd/github-issue-to-markdown/

ci: lint test build