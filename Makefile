
LIFECYCLE ?= local

all: build cov mutants

.PHONY: lint
lint:
	@echo "🧹 Linting..."
	@golangci-lint run --timeout=5m


.PHONY: build
build:
	@echo "📦 Building client and server..."
	@go build -o client ./cmd/client.go
	@go build -o server ./cmd/server.go


.PHONE: run
run: client


.PHONY: client
client:
	@echo "🚀 Running terminal client..."
	@go run ./cmd/client/main.go


.PHONY: server
server:
	@echo "📦 Building server..."
	@air -c .air.server.toml

.PHONY: load
load:
	@echo "🚀 Running load test..."
	@go run ./cmd/load/main.go -a 5000 -c 300


.PHONY: unit
unit:
	@echo "🧪 Running tests..."
	@go test -v ./src/... -coverprofile=cover.out -covermode=atomic


.PHONY: calc
calc:
	@echo "🧪 Checking test coverage threshold..."
	@go-test-coverage --config=./.coverage.yaml


.PHONY: coverage
coverage: unit calc


.PHONY: cov
cov: coverage


.PHONY: test
test: cov e2e


.PHONY: report
report: unit
	@echo "📊 Generating coverage report..."
	@go tool cover -html=cover.out


.PHONY: mutants
mutants:
	@echo "👾 Running mutation tester..."
	@go-mutesting ./game/...

.PHONY: e2e
e2e:
	@echo "🧪 Running end-to-end tests..."
	@go test -l ${LIFECYCLE}


.PHONY: image
image:
	@echo "📦 Building Server Docker image..."
	@docker build -t go-in-go-server:latest .


.PHONY: deploy
deploy:
	@echo "🚀 Deploying to Systemd..."
	@./bin/daemon.sh deploy


.PHONY: ssh-cottage
ssh-cottage:
	@echo "🚀 SSHing into the cottage server..."
	@ssh admin@cottage-mini-1.local

.PHONY: ssh-cottage
ssh-dads:
	@echo "🚀 SSHing into the server at dad's..."
	@ssh admin@dads-mini-2.local

