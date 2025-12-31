#Makefile
.PHONY: all build test lint 

# Variables pour garder le controle
BINARY_NAME=goticket-backend

all: build tes

build: 
	@echo "Building..."
	go build/ -o bin/$(BINARY_NAME) ./cmd/api

test: 
	@echo "Testing..."
	#-race pour les accès concurrents
	go test -race -v ./...

lint: 
	@echo "Linting..."
	golangci-lint run