.PHONY: build frontend backend test run docker clean

frontend:
	cd frontend && npm run build

backend:
	go build -ldflags="-s -w" -o bin/liuyao-server ./cmd/server

build: frontend backend

test:
	go test -v ./...

run: build
	./bin/liuyao-server

docker:
	docker build -t liuyao:latest .

clean:
	rm -rf bin web/dist/*
