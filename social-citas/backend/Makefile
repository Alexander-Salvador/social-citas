.PHONY: build test docker

build:
	go build -o server .

test:
	go test ./...

docker:
	docker build -t social-citas-backend .
