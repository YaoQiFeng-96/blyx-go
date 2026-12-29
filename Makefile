.PHONY: proto build run test tidy clean

MODULE := github.com/YaoQiFeng-96/blyx-go

proto:
	bash scripts/gen-proto.sh

tidy:
	go mod tidy

build:
	go build -o bin/gameserver ./cmd/gameserver
	go build -o bin/crossserver ./cmd/crossserver
	go build -o bin/backstage ./cmd/backstage
	go build -o bin/testclient ./cmd/testclient

run:
	go run ./cmd/gameserver -c configs/gameserver.properties

run-cross:
	go run ./cmd/crossserver -c configs/crossserver.properties

test:
	go test ./...

clean:
	rm -rf bin
