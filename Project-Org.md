# Go Project Organization & Modules Guide

## Overview

This guide explains how to structure Go projects properly, especially for large applications. It covers the difference between traditional GOPATH and modern Go Modules.

## Traditional GOPATH vs Modern Go Modules

### Old Way: GOPATH Workspace (Still installed on your system)

**Structure:**
```
$HOME/go/
├── bin/     # All compiled executables from all projects
├── src/     # ALL your source code goes here
│   ├── github.com/user1/project1/
│   ├── github.com/user2/project2/
│   └── your-projects/
└── pkg/     # Compiled packages shared across projects
```

**Characteristics:**
- Everything goes in one workspace (`$GOPATH`)
- All projects share the same dependency versions
- Can lead to dependency conflicts ("dependency hell")
- Must place code in `$GOPATH/src`
- Good for: Simple scripts, learning Go, global tools

### Modern Way: Go Modules (Recommended for projects)

**Structure:**
```
anywhere-on-your-system/
├── my-big-project/
│   ├── go.mod          # Project dependencies & module name
│   ├── go.sum          # Dependency checksums (lock file)
│   ├── main.go
│   ├── internal/       # Private packages (can't be imported)
│   ├── cmd/           # Multiple executables
│   └── pkg/           # Public packages (can be imported)
├── another-project/
│   ├── go.mod
│   └── main.go
└── third-project/
    ├── go.mod
    └── main.go
```

**Characteristics:**
- Each project is independent with its own dependencies
- Can be placed anywhere on your filesystem
- Automatic dependency management
- Version control for dependencies
- No dependency conflicts between projects
- Good for: Real applications, libraries, production code

## Go Module Concepts

### What is a Go Module?

A **Go Module** is:
- A collection of related Go packages stored in a directory tree
- Has a `go.mod` file at its root
- Defines the module's path (import path)
- Lists all dependencies with their versions
- Self-contained project with isolated dependencies

### go.mod File Example

```go
module github.com/yourusername/my-project

go 1.24

require (
    github.com/gorilla/mux v1.8.0
    github.com/lib/pq v1.10.9
)

replace (
    // Local development overrides if needed
)

exclude (
    // Versions to avoid if needed
)
```

### go.sum File

- Contains cryptographic checksums of dependencies
- Ensures reproducible builds
- Automatically maintained by Go tools
- Should be committed to version control

## Project Structure for Large Applications

### Recommended Directory Layout

```
your-big-project/
├── go.mod                 # Module definition
├── go.sum                 # Dependency checksums
├── README.md              # Project documentation
├── Makefile              # Build automation
├── .gitignore            # Git ignore rules
├── LICENSE               # License file
│
├── cmd/                  # Main applications (one subdirectory per executable)
│   ├── server/           # Web server executable
│   │   └── main.go
│   ├── cli/              # CLI tool executable  
│   │   └── main.go
│   └── worker/           # Background worker
│       └── main.go
│
├── internal/             # Private application code (can't be imported by other projects)
│   ├── auth/            # Authentication logic
│   │   ├── auth.go
│   │   └── jwt.go
│   ├── database/        # Database operations
│   │   ├── connection.go
│   │   └── migrations.go
│   ├── handlers/        # HTTP handlers
│   │   ├── users.go
│   │   └── products.go
│   └── middleware/      # HTTP middleware
│       ├── cors.go
│       └── logging.go
│
├── pkg/                 # Public library code (can be imported by other projects)
│   ├── models/          # Data models
│   │   ├── user.go
│   │   └── product.go
│   └── utils/           # Utility functions
│       ├── strings.go
│       └── validation.go
│
├── api/                 # API definitions
│   ├── openapi.yaml     # OpenAPI/Swagger specs
│   └── proto/           # Protocol buffer definitions
│
├── web/                 # Web assets
│   ├── static/          # CSS, JS, images
│   └── templates/       # HTML templates
│
├── configs/             # Configuration files
│   ├── config.yaml
│   └── docker-compose.yml
│
├── scripts/             # Build and deployment scripts
│   ├── build.sh
│   └── deploy.sh
│
├── docs/                # Additional documentation
│   ├── api.md
│   └── deployment.md
│
├── tests/               # Integration and end-to-end tests
│   ├── integration/
│   └── e2e/
│
└── vendor/              # Vendored dependencies (optional)
```

### Directory Purpose Explanation

| Directory | Purpose | Import Rules |
|-----------|---------|--------------|
| `cmd/` | Main applications, each subdirectory builds to an executable | - |
| `internal/` | Private code, implementation details | Cannot be imported by external projects |
| `pkg/` | Public library code that could be reused | Can be imported by external projects |
| `api/` | API contracts, definitions, schemas | - |
| `web/` | Web server templates, assets, static files | - |
| `configs/` | Configuration file templates and examples | - |
| `scripts/` | Scripts for building, installing, analysis, etc. | - |
| `docs/` | Design and user documents | - |
| `tests/` | Additional external test apps and test data | - |

## Working with Go Modules

### Creating a New Project

```bash
# 1. Create project directory (anywhere on your system)
mkdir ~/my-awesome-project
cd ~/my-awesome-project

# 2. Initialize Go module
go mod init github.com/yourusername/my-awesome-project

# 3. Create your code structure
mkdir -p cmd/server internal/handlers pkg/models

# 4. Start coding!
```

### Common Go Module Commands

```bash
# Initialize a new module
go mod init [module-name]

# Add dependencies (automatically when you import and build)
go get github.com/gorilla/mux

# Add specific version
go get github.com/gorilla/mux@v1.8.0

# Update dependencies
go get -u ./...

# Remove unused dependencies
go mod tidy

# Verify dependencies
go mod verify

# Download dependencies to local cache
go mod download

# Copy dependencies to vendor folder
go mod vendor
```

### Building and Running

```bash
# Run main.go in current directory
go run .

# Run specific main file
go run cmd/server/main.go

# Build all executables
go build ./...

# Build specific executable
go build ./cmd/server

# Build with custom output name
go build -o myapp ./cmd/server

# Install to $GOPATH/bin (for global tools)
go install ./cmd/server

# Run tests
go test ./...

# Run tests with verbose output
go test -v ./...
```

## Best Practices for Large Projects

### 1. Module Naming
- Use your repository URL: `github.com/username/project`
- Use company domain: `company.com/team/project`
- Be consistent across your organization

### 2. Package Organization
- Keep packages focused and cohesive
- Use `internal/` for implementation details
- Use `pkg/` for reusable components
- One package per directory

### 3. Import Paths
```go
// Good - descriptive and clear
import (
    "github.com/yourusername/project/internal/auth"
    "github.com/yourusername/project/pkg/models"
)

// Avoid - too generic
import (
    "github.com/yourusername/project/utils"
    "github.com/yourusername/project/common"
)
```

### 4. Dependency Management
- Pin major versions in production
- Keep dependencies up to date
- Use `go mod tidy` regularly
- Commit `go.sum` to version control

### 5. Multiple Executables
```go
// cmd/server/main.go
package main

import "github.com/yourusername/project/internal/handlers"

func main() {
    handlers.StartServer()
}
```

```go
// cmd/cli/main.go  
package main

import "github.com/yourusername/project/internal/commands"

func main() {
    commands.ExecuteCLI()
}
```

## Migration from GOPATH to Modules

If you have existing GOPATH projects:

```bash
# 1. Copy project out of GOPATH
cp -r $GOPATH/src/github.com/user/project ~/project

# 2. Navigate to project
cd ~/project

# 3. Initialize module
go mod init github.com/user/project

# 4. Let Go resolve dependencies
go mod tidy

# 5. Test everything works
go test ./...
```

## Comparison Summary

| Aspect | GOPATH | Modules |
|--------|--------|---------|
| **Location** | Must be in `$GOPATH/src` | Anywhere |
| **Dependencies** | Global, shared | Per-project, isolated |
| **Versioning** | None | Semantic versioning |
| **Conflicts** | Common | Rare |
| **Flexibility** | Limited | High |
| **Best for** | Learning, simple scripts | Production applications |
| **Status** | Legacy (still supported) | Current standard |

## Recommendations for Your Setup

1. **Keep GOPATH setup** - Good for global tools and learning
2. **Use Modules for real projects** - Create them outside GOPATH
3. **Start new projects with modules** - `go mod init`
4. **Structure large projects properly** - Use `cmd/`, `internal/`, `pkg/` layout
5. **Version control `go.mod` and `go.sum`** - Essential for reproducible builds

## Next Steps

1. Choose your project structure based on size and complexity
2. Initialize with `go mod init` when starting new projects  
3. Use the recommended directory layout for large applications
4. Practice with a sample project to understand the workflow

This approach gives you the flexibility of both worlds - global tools via GOPATH and professional project management via modules!
