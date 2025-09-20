# Syntra CLI

**Syntra CLI** is a powerful command-line tool that creates secure tunnels to expose your local services to the internet, similar to ngrok. Built to work seamlessly with the Syntra backend service.

## Features

- 🚀 **Instant Tunnels**: Expose localhost to the internet in seconds
- 🔒 **Secure HTTPS**: All tunnels use secure HTTPS connections
- 🌍 **Global Access**: Make your local services accessible worldwide  
- 📊 **Real-time Analytics**: Monitor requests, response times, and traffic
- 🎯 **Custom Subdomains**: Request specific subdomains (when available)
- 🔐 **Authentication**: Optional HTTP basic auth protection
- 🌐 **Multiple Regions**: Choose from different global regions
- 📱 **Cross-platform**: Works on Windows, macOS, and Linux

## Installation

### Download Binary (Recommended)

Download the latest binary for your platform from the [releases page](https://github.com/Salty-Bear/syntra-cli/releases).

### Build from Source

```bash
git clone https://github.com/Salty-Bear/syntra-cli.git
cd syntra-cli
go build -o syntra
```

### Install with Go

```bash
go install github.com/Salty-Bear/syntra-cli@latest
```

## Quick Start

```bash
# Expose port 3000 to the internet
syntra tunnel 3000

# Expose port 8080 with authentication
syntra tunnel 8080 --auth user:password

# List all active tunnels
syntra list

# Check tunnel status
syntra status <tunnel-id>

# Stop a specific tunnel
syntra stop <tunnel-id>
```

## Usage

### Basic Tunneling

```bash
# Expose a local web server on port 3000
syntra tunnel 3000
```

This will create a secure tunnel and provide you with a public URL like:
```
🌐 Public URL: https://abc123-user.syntra.dev
```

### Advanced Options

```bash
# Tunnel with custom authentication
syntra tunnel 8080 --auth myuser:mypassword

# Request a specific subdomain
syntra tunnel 3000 --subdomain myapp

# Use a different region
syntra tunnel 5000 --region eu

# Connect to a custom server
syntra tunnel 3000 --server wss://my-syntra-server.com
```

### Managing Tunnels

```bash
# List all active tunnels
syntra list

# Get detailed status of a tunnel
syntra status abc12345

# Stop a specific tunnel
syntra stop abc12345

# Stop all tunnels
syntra stop --all
```

### Configuration

```bash
# Set default server URL
syntra config set server wss://api.syntra.dev

# Set default user ID
syntra config set user my-user-id

# Set default region
syntra config set region eu

# View current configuration
syntra config list

# Reset to defaults
syntra config reset
```

## Commands

| Command | Description |
|---------|-------------|
| `syntra tunnel <port>` | Create a tunnel to localhost:port |
| `syntra list` | List all active tunnels |
| `syntra status <id>` | Show detailed tunnel status |
| `syntra stop <id>` | Stop a specific tunnel |
| `syntra config` | Manage CLI configuration |

## Configuration

Syntra CLI stores its configuration in `~/.syntra/config.json`. You can modify this file directly or use the `syntra config` commands.

### Default Configuration

```json
{
  "server": "wss://api.syntra.dev",
  "user_id": "",
  "region": "us", 
  "verbose": false
}
```

## Examples

### Expose a Local Web App

```bash
# Start your local development server
npm start # (runs on http://localhost:3000)

# In another terminal, create a tunnel
syntra tunnel 3000

# Your app is now accessible at https://xyz123-hostname.syntra.dev
```

### Share a Local API

```bash
# Start your API server
python -m http.server 8000

# Create a tunnel with authentication
syntra tunnel 8000 --auth admin:secret

# Share the URL with your team
```

### Test Webhooks

```bash
# Start your webhook handler
node webhook-server.js # (runs on port 4000)

# Create a tunnel
syntra tunnel 4000

# Use the public URL for webhook configuration
```

## Security

- All tunnels use secure WebSocket connections (WSS)
- Traffic is encrypted end-to-end
- Optional HTTP basic authentication
- Tunnels are isolated per user
- Automatic cleanup of inactive tunnels

## Troubleshooting

### Connection Issues

```bash
# Enable verbose logging
syntra tunnel 3000 --verbose

# Check if the local service is running
curl http://localhost:3000

# Verify server connectivity
syntra config get server
```

### Common Issues

1. **Port already in use**: Make sure your local service is running on the specified port
2. **Connection timeout**: Check your internet connection and firewall settings
3. **Authentication failed**: Verify your user ID and server URL in the config

## Development

### Building

```bash
# Build for current platform
go build -o syntra

# Build for all platforms
.\build.bat  # Windows
./build.sh   # Unix/Linux
```

### Testing

```bash
go test ./...
```

## License

MIT License - see [LICENSE](LICENSE) for details.

## Support

- 📧 Email: support@syntra.dev
- 🐛 Issues: [GitHub Issues](https://github.com/Salty-Bear/syntra-cli/issues)
- 📖 Documentation: [docs.syntra.dev](https://docs.syntra.dev)

## Contributing

Contributions are welcome! Please read our [Contributing Guide](CONTRIBUTING.md) for details.

---

Made with ❤️ by the Syntra team