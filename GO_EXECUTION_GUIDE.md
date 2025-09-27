# Go Code Execution Guide

## Understanding Go Code Execution

Go offers several ways to execute code, each serving different purposes:

## 1. Direct Execution with `go run`

### What it does:
- Compiles and runs Go source code in one step
- Temporary compilation (no permanent executable created)
- Perfect for development and testing

### Usage:
```bash
go run filename.go
go run *.go                    # Run multiple files
go run .                       # Run all .go files in current directory
```

### Example:
```bash
go run hello.go
```

**Pros:** Quick for testing and development
**Cons:** Recompiles every time, slower for repeated execution

## 2. Build and Execute with `go build`

### What it does:
- Compiles Go source code into an executable binary
- Creates a standalone executable file
- Optimized for production and distribution

### Usage:
```bash
go build filename.go           # Creates executable named 'filename'
go build -o myapp filename.go  # Creates executable named 'myapp'
go build .                     # Build current package
```

### Example:
```bash
go build hello.go    # Creates 'hello' executable
./hello              # Run the executable
```

**Pros:** Fast execution, distributable, no Go installation needed on target machine
**Cons:** Extra build step required

## 3. Install with `go install`

### What it does:
- Compiles and installs the executable to `$GOPATH/bin` or `$GOBIN`
- Makes the program globally available in your PATH

### Usage:
```bash
go install filename.go
go install .
```

### Example:
```bash
go install hello.go
hello                # Run from anywhere (if $GOPATH/bin is in PATH)
```

## 4. Go Modules (Modern Approach)

### For larger projects, use Go modules:

```bash
# Initialize a new module
go mod init myproject

# Create main.go
# Run with:
go run .

# Build with:
go build .

# Install with:
go install .
```

## Key Concepts

### Package Structure
- Every Go file starts with `package` declaration
- `package main` creates an executable
- Other package names create libraries
- `func main()` is the entry point for executables

### Compilation
- Go is a compiled language
- Cross-compilation supported (build for different OS/architecture)
- Fast compilation times
- Static linking (single executable with all dependencies)

### Examples from Our Test Files

#### hello.go (Basic Program)
```bash
# Method 1: Direct run
go run hello.go

# Method 2: Build then run
go build hello.go
./hello

# Method 3: Install (makes globally available)
go install hello.go
hello
```

#### webserver.go (Web Server)
```bash
# Run the web server
go run webserver.go

# Or build and run
go build webserver.go
./webserver

# Then visit http://localhost:8080 in browser
```

## Performance Comparison

| Method | Compilation | Execution Speed | Use Case |
|--------|-------------|-----------------|----------|
| `go run` | Every time | Medium | Development/Testing |
| `go build` | Once | Fast | Production |
| `go install` | Once | Fast | Tools/Utilities |

## Best Practices

1. **Development:** Use `go run` for quick testing
2. **Production:** Use `go build` for deployment
3. **Tools:** Use `go install` for utilities you want to use globally
4. **Large Projects:** Use Go modules with `go mod init`

## Testing the Installation

All methods work with your Go 1.24.7 installation:
- ✅ `go run` - Tested with hello.go
- ✅ `go build` - Created hello executable
- ✅ Direct execution - ./hello works perfectly

Your Go installation is fully functional and ready for any type of Go development!