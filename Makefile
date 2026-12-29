.PHONY: build run check ui

build: ui
	go build -o recall .

run: build
	./recall

check: ui
	npm --prefix web test
	go vet ./...
	go test -race ./...

ui: web/node_modules/.package-lock.json
	npm --prefix web run build

web/node_modules/.package-lock.json: web/package.json web/package-lock.json
	npm --prefix web ci
