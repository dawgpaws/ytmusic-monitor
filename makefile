# Configurable vars
IMAGE_NAME := ytmusic-monitor
DOCKER_CONTEXT := nas
PLATFORM := linux/amd64
COMPOSE_FILE := docker-compose.yml

# Optional tag
TAG := latest
FULL_IMAGE := $(IMAGE_NAME):$(TAG)

# Build Go binary
.PHONY: go-build
go-build:
	go build -o ytmusic-monitor main.go

# Build Docker image for target platform
.PHONY: build
build:
	docker buildx build \
		--platform=$(PLATFORM) \
		-t $(FULL_IMAGE) .

# Compose deploy using context
.PHONY: deploy
deploy:
	docker save ytmusic-monitor | docker --context nas load

# Rebuild and deploy
.PHONY: redeploy
redeploy: build deploy start

# Start the stack
.PHONY: start
start:
	docker --context $(DOCKER_CONTEXT) compose -f $(COMPOSE_FILE) up -d --remove-orphans

# Stop the stack
.PHONY: stop
stop:
	docker --context $(DOCKER_CONTEXT) compose -f $(COMPOSE_FILE) down

# Get logs
.PHONY: logs
logs:
	docker --context $(DOCKER_CONTEXT) compose -f $(COMPOSE_FILE) logs -f

# Clean local binary
.PHONY: clean
clean:
	rm -f ytmusic-monitor