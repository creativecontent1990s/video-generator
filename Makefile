.PHONY: help build run test docker-build docker-run k8s-deploy k8s-delete clean
#comment
# Variables
APP_NAME = heygen-cronjob
DOCKER_IMAGE = heygen-video-generator
VERSION ?= latest

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the Go binary
	go build -o $(APP_NAME) .

run: ## Run the application locally
	go run main.go

test: ## Run tests
	go test -v ./...

fmt: ## Format Go code
	go fmt ./...

lint: ## Run golangci-lint
	golangci-lint run

mod-tidy: ## Tidy Go modules
	go mod tidy

docker-build: ## Build Docker image
	docker build -t $(DOCKER_IMAGE):$(VERSION) .

docker-run: ## Run Docker container locally
	docker run -e HEY_GEN_AUTH_KEY="$$HEY_GEN_AUTH_KEY" \
		-v /Users/ashishkumar/aivideo:/videos \
		$(DOCKER_IMAGE):$(VERSION)

k8s-deploy: ## Deploy to Kubernetes
	kubectl apply -f k8s/serviceaccount.yaml
	kubectl apply -f k8s/secret.yaml
	kubectl apply -f k8s/pvc.yaml
	kubectl apply -f k8s/cronjob.yaml

k8s-delete: ## Delete from Kubernetes
	kubectl delete -f k8s/cronjob.yaml
	kubectl delete -f k8s/pvc.yaml
	kubectl delete -f k8s/secret.yaml
	kubectl delete -f k8s/serviceaccount.yaml

k8s-logs: ## View logs from the latest pod
	kubectl logs -l app=heygen-video-generator --tail=100 -f

k8s-trigger: ## Manually trigger a job
	kubectl create job --from=cronjob/heygen-video-generator manual-$$(date +%s)

clean: ## Clean build artifacts
	rm -f $(APP_NAME)
	go clean

all: fmt mod-tidy build test ## Run fmt, mod-tidy, build, and test