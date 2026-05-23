.PHONY: build run test lint clean cross

BINARY=stockidx

build:
	go build -ldflags="-s -w" -o $(BINARY) .

run: build
	./$(BINARY)

test:
	go test -v -race -count=1 ./...

lint:
	go vet ./...
	test -z "$$(go fmt ./...)"

coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -1

cross:
	GOOS=linux  GOARCH=amd64 go build -ldflags="-s -w" -o $(BINARY)-linux  .
	GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o $(BINARY)-darwin .
	GOOS=linux  GOARCH=arm64 go build -ldflags="-s -w" -o $(BINARY)-arm64  .

clean:
	rm -f $(BINARY) $(BINARY)-linux $(BINARY)-darwin $(BINARY)-arm64 coverage.out
