BINARY=petal
PKG=./cmd/petal

.PHONY: build test vet run-mock clean

build:
	go build -o $(BINARY) $(PKG)

test:
	go test ./...
	go vet ./...

vet:
	go vet ./...

run-mock:
	go run $(PKG) run --mock "Hello"

clean:
	rm -f $(BINARY)

build-all:
	GOOS=linux GOARCH=amd64 go build -o dist/petal-linux-amd64 $(PKG)
	GOOS=darwin GOARCH=arm64 go build -o dist/petal-darwin-arm64 $(PKG)
	GOOS=windows GOARCH=amd64 go build -o dist/petal-windows-amd64.exe $(PKG)
