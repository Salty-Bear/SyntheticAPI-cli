# Syntra CLI - Simple Testing Framework

A lightweight CLI tool for exposing your local development server to external testers through a secure tunnel.

## Quick Start

```bash
# Expose your default localhost:3000 app
./syntra

# Expose a different port
./syntra -port 8080

# Connect to a different server
./syntra -server your-server.com:8080 -port 3000
```

## Options

- `-port` - Local port to expose (default: 3000)
- `-server` - Server address (default: your-server.com:8080)  
- `-client` - Client ID for the tunnel (default: client1)

## Example

```bash
# Start your local development server
npm start  # Usually runs on localhost:3000

# In another terminal, start the tunnel
./syntra -port 3000

# Share the public URL with testers
```

## Building

```bash
go build -o syntra main.go
```

Perfect for:
- Sharing local development with testers
- Running automated tests against your full-stack app
- Quick demos without deployment