# List available recipes
default:
    @just --list

# Build dotman binary
build:
    go build -o bin/dotman ./main.go

# Run linters using golangci-lint
lint:
    golangci-lint run ./...

# Run tests
test:
    go test -v ./...

# Format Go code using goimports
fmt:
    goimports -w -local "github.com/elmhuangyu/dotman" .

# Check formatting without modifying files
fmt-check:
    @test -z "$($(go env GOPATH)/bin/goimports -local github.com/elmhuangyu/dotman -l . 2>/dev/null || goimports -local github.com/elmhuangyu/dotman -l .)" || (echo "Unformatted Go files found:" && goimports -local github.com/elmhuangyu/dotman -l . && exit 1)

# Run go mod tidy
tidy:
    go mod tidy

# Update Go dependencies
update-deps:
    go get -u ./...
    @just tidy

# Clean build artifacts
clean:
    rm -rf bin
