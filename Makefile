BINARY  := repo-validator
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
IMAGE   := ghcr.io/timholm/repo-validator:latest
LDFLAGS := -ldflags "-s -w -X main.version=$(VERSION)"

.PHONY: build test clean lint docker push deploy

build:
	go build $(LDFLAGS) -o bin/$(BINARY) .

test:
	go test ./... -v -race -count=1

clean:
	rm -rf bin/ tmp/

lint:
	go vet ./...

docker:
	docker build -t $(IMAGE) .

push: docker
	docker push $(IMAGE)

deploy:
	kubectl apply -f deploy/

run-validate:
	go run . validate --repo $(REPO)

run-serve:
	go run . serve --port 8080
