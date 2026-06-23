# Accounting Backend API

A lightweight REST API for basic accounting and transaction tracking. Built with Go and the Gin Web Framework as an educational training project.

## Requirements 

* Go 1.22+ (or newer)
* Docker

## Running tests

Run all tests with coverage analysis:

```
go test -v -coverprofile=coverage.out ./...
```

View the detailed statement coverage breakdown in your browser:

```
go tool cover -html=coverage.out
```

## Docker deployment

Run the entire application environment inside a Docker container:

```
docker compose up -d --build
```
