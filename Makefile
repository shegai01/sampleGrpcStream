.phony: run
PORT=50051
server:
	go run ./cmd/server/server.go

client:
	go run ./cmd/client/client.go
run: server client

stop:
	@fuser -k ${PORT}/tcp 