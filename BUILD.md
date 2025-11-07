# Go Client AirSim Build Instructions

## Requirements

- Go 1.21 or higher
- Microsoft AirSim (for testing)

## Dependency Installation

```bash
go mod tidy
```

## Building

### Library Build

```bash
go build
```

### Example Build

```bash
go build -o example/airsim_example example/main.go
```

### Test Build

```bash
go test -c
```

## Running Tests

```bash
# Run all tests
go test -v

# Run tests with coverage
go test -v -cover

# Run specific test
go test -v -run TestVector3r
```

## Running Example

```bash
# Run main example
go run example/main.go

# Run compiled example
./example/airsim_example
```

## Project Structure

```
airsim/
├── go.mod              # Go module
├── go.sum              # Dependency hashes
├── types.go            # Data type definitions
├── utils.go            # Utility functions and mathematical operations
├── client.go           # Base client
├── multirotor.go       # Multirotor client
├── car.go              # Car client
├── types_test.go       # Type and utility tests
├── example/
│   └── main.go         # Example usage
├── README.md           # Documentation
└── BUILD.md            # Build instructions
```

## Using in Other Projects

### Adding as a Dependency

```bash
go get github.com/your-username/airsim-go
```

### Importing in Code

```go
import "github.com/your-username/airsim-go"
```

## Debugging

### Enabling Logging

```go
import "log"

// Enable verbose logging
log.SetFlags(log.LstdFlags | log.Lshortfile)
```

### Checking Connection

```go
client := airsim.NewMultirotorClient("127.0.0.1", 41451, 30*time.Second)

// Check ping
ping, err := client.Ping()
if err != nil {
    log.Printf("Connection error: %v", err)
    return
}
fmt.Printf("Ping: %v\n", ping)
```

## Performance

### Benchmarks

```bash
# Run benchmarks
go test -bench=.

# Run benchmarks with memory profiling
go test -bench=. -benchmem
```

### Optimizations

1. Use object pools for frequently created structures
2. Avoid allocations in hot paths
3. Use sync.Pool for temporary objects

## Compatibility

### Go Versions

- Go 1.21+ (recommended)
- Go 1.20+ (minimum)

### Platforms

- Linux (amd64, arm64)
- macOS (amd64, arm64)
- Windows (amd64, arm64)

## License

This project is distributed under the same license as Microsoft AirSim.

## Support

If you encounter issues:

1. Check Go version: `go version`
2. Verify dependencies: `go mod verify`
3. Run tests: `go test -v`
4. Create an issue with a detailed description of the problem
