.PHONY: run test build wasm clean

run:
	go run ./cmd/supermario

test:
	go test -v ./...

build:
	mkdir -p dist
	go build -o dist/supermario ./cmd/supermario

wasm:
	mkdir -p dist/web
	cp web/index.html dist/web/
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" dist/web/wasm_exec.js 2>/dev/null || cp "$$(go env GOROOT)/misc/wasm/wasm_exec.js" dist/web/wasm_exec.js
	GOOS=js GOARCH=wasm go build -o dist/web/supermario.wasm ./cmd/supermario

clean:
	rm -rf dist mario_save.json
