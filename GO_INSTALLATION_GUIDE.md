# Go 1.24.7 Installation Guide

## Installation Process

This document describes how Go 1.24.7 was installed on your Linux system from scratch.

### Prerequisites
- Linux system (Ubuntu/Debian based)
- sudo access
- curl for downloading

### Step 1: Remove Previous Installation
```bash
# Remove any existing Go installation
sudo rm -rf /usr/local/go
```

### Step 2: Download Go 1.24.7
```bash
# Navigate to temporary directory
cd /tmp

# Download Go 1.24.7 from official source
curl -LO https://go.dev/dl/go1.24.7.linux-amd64.tar.gz
```

### Step 3: Extract and Install
```bash
# Extract Go to /usr/local/go
sudo tar -C /usr/local -xzf go1.24.7.linux-amd64.tar.gz
```

### Step 4: Configure Environment Variables
Added the following to `~/.bashrc`:
```bash
# Go language configuration
export GOROOT=/usr/local/go
export GOPATH=$HOME/go
export PATH=$PATH:$GOROOT/bin:$GOPATH/bin
```

### Step 5: Create Workspace Structure
```bash
# Create Go workspace directories
mkdir -p $HOME/go/{bin,src,pkg}
```

### Step 6: Apply Configuration
```bash
# Reload bashrc to apply new configuration
source ~/.bashrc
```

### Step 7: Clean Up
```bash
# Remove downloaded archive
rm /tmp/go1.24.7.linux-amd64.tar.gz
```

## Environment Configuration

### Environment Variables
- **GOROOT**: `/usr/local/go` - Where Go is installed
- **GOPATH**: `$HOME/go` - Your Go workspace
- **PATH**: Updated to include `$GOROOT/bin` and `$GOPATH/bin`

### Directory Structure
```
$HOME/go/
├── bin/     # Compiled executables
├── src/     # Source code
└── pkg/     # Package objects
```

## Verification Commands

### Check Installation
```bash
go version                    # Should show: go version go1.24.7 linux/amd64
go env                       # Show all Go environment variables
which go                     # Should show: /usr/local/go/bin/go
```

### Environment Check
```bash
echo $GOROOT                 # Should show: /usr/local/go
echo $GOPATH                 # Should show: /home/aakash32/go
echo $PATH                   # Should include Go paths
```

## Installation Status: ✅ SUCCESSFUL

- Go 1.24.7 installed successfully
- Environment variables properly configured  
- Workspace structure created
- Installation verified with sample programs

## Next Steps

1. Start coding in Go!
2. Use `go run filename.go` to run Go programs directly
3. Use `go build filename.go` to compile executables
4. Use `go mod init project-name` to create Go modules for larger projects

## Sample Programs Created

1. **hello.go** - Basic Hello World with Go features demonstration
2. **webserver.go** - Simple HTTP web server example

Both programs tested and working correctly!