.PHONY: run test test-cover docs wasm-exec build-wasm serve clean

run:
	go run ./cmd/capyqueens

test:
	go test -v ./...

test-cover:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out
	go tool cover -html=coverage.out -o coverage.html

docs:
	@echo "Documentation server running at http://localhost:6060/github.com/rmerezha/capyqueens"
	go run golang.org/x/pkgsite/cmd/pkgsite@latest -http=:6060

wasm-exec:
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" web/wasm_exec.js 2>/dev/null || cp "$$(go env GOROOT)/misc/wasm/wasm_exec.js" web/wasm_exec.js

build-wasm: wasm-exec
	GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o web/main.wasm ./cmd/capyqueens

serve: build-wasm
	python3 -m http.server 8080 -d web

clean:
	rm -f web/main.wasm coverage.out coverage.html