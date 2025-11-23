# azc - Azure Container Apps CLI

A terminal UI for managing Azure Container Apps, inspired by [k9s](https://k9scli.io/).

![License](https://img.shields.io/badge/license-Apache%202.0-blue.svg)

## Overview

`azc` provides a fast and intuitive terminal-based interface for managing Azure Container Apps. Navigate, observe, and manage your container apps without leaving your terminal.

## Features

- **Interactive TUI** - Beautiful terminal interface for managing container apps
- **Real-time Updates** - Auto-refresh to keep you informed
- **Context Switching** - Easily switch between subscriptions and resource groups
- **Quick Actions** - Start, stop, restart, and delete container apps with a keystroke
- **Detailed Views** - Inspect container app configurations and YAML manifests
- **Multiple Auth Methods** - Supports Azure CLI, Service Principal, and Managed Identity
- **Vim-style Navigation** - Familiar keybindings for efficient workflow

## Installation

### Prerequisites

- Go 1.21 or later
- Azure CLI (for authentication)

### Build from Source

```bash
git clone https://github.com/ivanovaleksandar/azc.git
cd azc
go build -o azc cmd/azc/main.go
sudo mv azc /usr/local/bin/
```

### Using Go Install

```bash
go install github.com/azc/cmd/azc@latest
```

## Quick Start

### 1. Authenticate with Azure

```bash
az login
```

### 2. Add a Context

```bash
# Add a context for an entire subscription
azc context add my-prod xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx

# Or add a context for a specific resource group
azc context add my-prod-rg xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx my-resource-group
```

### 3. Start azc

```bash
azc
```

## Usage

### Context Management

Contexts allow you to switch between different Azure subscriptions and resource groups.

```bash
# Add a new context
azc context add <name> <subscription-id> [resource-group]

# List all contexts
azc context list

# Switch to a context
azc context use <name>

# Delete a context
azc context delete <name>
```

### Keybindings

#### Navigation
- `↑/↓` or `k/j` - Navigate up/down
- `Enter` - Show details
- `Esc` - Go back / Clear filter

#### Actions
- `r` - Refresh container apps list
- `d` - Delete selected container app
- `s` - Show details of selected container app
- `l` - View logs (coming soon)
- `/` - Filter (coming soon)
- `Ctrl+R` - Restart selected container app
- `Ctrl+S` - Stop selected container app

#### Detail View
- `y` - Show YAML manifest
- `Esc` or `q` - Go back

#### General
- `?` - Show help
- `q` - Quit application

## Configuration

Configuration is stored in `~/.config/azc/config.yaml`

Example configuration:

```yaml
currentContext: prod
contexts:
  - name: prod
    subscriptionId: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
    resourceGroup: my-prod-rg
  - name: dev
    subscriptionId: yyyyyyyy-yyyy-yyyy-yyyy-yyyyyyyyyyyy
    resourceGroup: my-dev-rg
settings:
  refreshInterval: 30
  theme: default
  logLevel: info
  enableMouse: true
  showNamespace: true
keyBindings:
  quit: q
  help: "?"
  refresh: r
  delete: d
  logs: l
  describe: enter
  back: esc
  restart: ctrl+r
  stop: ctrl+s
```

## Authentication

`azc` uses Azure's DefaultAzureCredential, which tries authentication methods in this order:

1. **Environment Variables** - `AZURE_CLIENT_ID`, `AZURE_CLIENT_SECRET`, `AZURE_TENANT_ID`
2. **Managed Identity** - If running on Azure resources
3. **Azure CLI** - Credentials from `az login`
4. **Azure PowerShell** - Credentials from Azure PowerShell

The easiest method for local development is using Azure CLI:

```bash
az login
```

For automation/CI/CD, use Service Principal:

```bash
export AZURE_CLIENT_ID="your-client-id"
export AZURE_CLIENT_SECRET="your-client-secret"
export AZURE_TENANT_ID="your-tenant-id"
```

## Architecture

```
azc/
├── cmd/azc/           # Main entry point
├── internal/
│   ├── azure/         # Azure SDK client wrappers
│   ├── config/        # Configuration management
│   ├── model/         # Data models
│   ├── view/          # TUI views
│   ├── app/           # Application state
│   └── ui/            # UI components
└── assets/            # Themes and resources
```

## Roadmap

### Phase 1 - Foundation ✅
- [x] Azure authentication
- [x] List container apps
- [x] Basic TUI with navigation
- [x] Context switching
- [x] Detail view

### Phase 2 - Core Features (In Progress)
- [x] Delete container apps
- [x] Restart/Stop container apps
- [x] Log streaming
- [ ] Filter/search functionality
- [ ] Replica management

### Phase 3 - Advanced Features
- [ ] Revision management
  - [x] View revisions
  - [x] Restart revisions
  - [ ] Activate/deactivate revisions
  - [ ] Traffic splitting
- [ ] Environment management
- [ ] Dapr components viewing
- [ ] Metrics and monitoring
- [ ] Port forwarding
- [ ] Shell access (exec into containers)

### Phase 4 - Polish
- [ ] Custom themes/skins
- [ ] Plugin system
- [ ] Better error handling
- [ ] Performance optimizations
- [ ] Comprehensive documentation

## Differences from k9s

| Feature | k9s (Kubernetes) | azc (Azure Container Apps) |
|---------|------------------|---------------------------|
| **Context** | Kubeconfig clusters | Azure subscriptions + RGs |
| **API** | Kubernetes API | Azure ARM API |
| **Resources** | Pods, Deployments, etc. | Container Apps, Revisions, Replicas |
| **Watch** | K8s watch API (real-time) | Polling-based refresh |
| **Authentication** | Kubeconfig | Azure credentials |

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

### Development Setup

```bash
# Clone the repository
git clone https://github.com/yourusername/azc.git
cd azc

# Install dependencies
go mod download

# Build
go build -o azc cmd/azc/main.go

# Run
./azc
```

## License

This project is licensed under the Apache License 2.0 - see the LICENSE file for details.

This project is inspired by [k9s](https://github.com/derailed/k9s) by Fernand Galiana, which is also licensed under Apache 2.0.

## Acknowledgments

- [k9s](https://github.com/derailed/k9s) - For the inspiration and excellent UX design
- [tview](https://github.com/rivo/tview) - For the amazing TUI framework
- [Azure SDK for Go](https://github.com/Azure/azure-sdk-for-go) - For Azure integration

## Support

- 🐛 [Report a bug](https://github.com/yourusername/azc/issues)
- 💡 [Request a feature](https://github.com/yourusername/azc/issues)
- 📖 [Documentation](https://github.com/yourusername/azc/wiki)

## Author

Built with ❤️ for the Azure community
