#!/bin/bash
set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

print_status()  { echo -e "${GREEN}[INFO]${NC} $1"; }
print_warning() { echo -e "${YELLOW}[WARN]${NC} $1"; }
print_error()   { echo -e "${RED}[ERROR]${NC} $1"; }

if ! command -v go &> /dev/null; then
    print_error "Go is not installed."
    exit 1
fi

if [ ! -f "main.go" ]; then
    print_error "main.go not found in current directory"
    exit 1
fi

if [ -f "main" ] && [ "main" -nt "main.go" ] && [ "main" -nt "jira.go" ]; then
    print_status "Binary 'main' already exists and is up to date"
else
    print_status "Building main binary..."

    if [ ! -f "go.mod" ]; then
        print_warning "go.mod not found, initializing Go module..."
        go mod init jira-helper
    fi

    print_status "Downloading dependencies..."
    go mod tidy

    print_status "Running: go build -o main ."
    if go build -o main .; then
        print_status "Build successful!"
        chmod +x main
    else
        print_error "Build failed!"
        exit 1
    fi
fi

print_status "Build process completed."
print_status "Run: ./main [JIRA-ID1] [JIRA-ID2] ..."
