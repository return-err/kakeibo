.PHONY: run-backend run-gateway test fmt

run-backend:
	go run -C backend ./cmd/kakeibo

run-gateway:
	go run -C gateway . -dir ../frontend

test:
	go test -C backend ./...

fmt:
	gofmt -l backend gateway
	go vet -C backend ./...