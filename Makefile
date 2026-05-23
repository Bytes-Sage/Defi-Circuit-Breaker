.PHONY: run test build docker-build swagger

run: swagger
	go run cmd/server/main.go

test:
	go test -v ./... -cover

build: swagger
	go build -o bin/server cmd/server/main.go

docker-build:
	docker build -t defi-circuit-breaker .

swagger:
	go run github.com/swaggo/swag/cmd/swag init -g cmd/server/main.go

clean:
	rm -rf bin/
	rm -rf docs/
