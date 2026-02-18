.PHONY: build run test clean web-install web-dev web-build

build:
	go build -o bin/server ./cmd/server

run: build
	./bin/server

test:
	go test ./... -v

clean:
	rm -rf bin/

web-install:
	cd web && npm install

web-dev:
	cd web && npm run dev

web-build:
	cd web && npm run build
