.PHONY: build pack
build:
	mkdir -p bin
	go build -trimpath -o bin/filemanager-worker ./cmd/filemanager-worker

pack:
	bash scripts/pack.sh dist
