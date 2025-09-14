.PHONY: all build run clean

BINARY_NAME=rag-app
GO_FILES=$(wildcard *.go) $(wildcard pkg/*/*.go)

all: build

build:
	@echo "Building the application..."
	@go build -o $(BINARY_NAME) main.go

run: build
	@echo "Running the application..."
	@./$(BINARY_NAME)

clean:
	@echo "Cleaning up..."
	@rm -f $(BINARY_NAME)
