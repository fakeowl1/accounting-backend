test:
	go test ./... -v -coverprofile=coverage.out

build:
	go build -v -o app cmd/app/main.go
