clear:
	clear

tidy:
	go mod tidy

exec:
	go run ./cmd/main.go

run: clear tidy exec

.phony: clear exec run
