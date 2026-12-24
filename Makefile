DOCKER_USERNAME ?= fakeowl1
APPLICATION_NAME ?= accounting-backend
GIT_HASH ?= $(shell git log --format="%h" -n 1)

test:
	go test ./... -v -coverprofile=coverage.out

build:
	docker buildx build -t ${DOCKER_USERNAME}/${APPLICATION_NAME}:${GIT_HASH} .
