# Dockerclean

Dockerclean safely analyzes and cleans unused Docker resources, keeping development environments lean and efficient.

## Features

- Analyze disk usage of Docker images, containers, volumes, and build cache.
- Safe prune: removes unused resources without risking active containers.
- Full prune: removes all unused Docker resources with confirmation prompt.
- Color-coded output for quick readability.

## Prerequisites

- Go 1.21 or higher
- Docker installed and running

## Installation
```bash
go install github.com/pozadkey/dockerclean/cmd/dockerclean@latest
```

## Usage

### Analyze Docker usage:
```bash
dockerclean analyze
```

### Safe prune:
```bash
dockerclean prune --safe
```

### Normal prune (confirmation required):
```bash
dockerclean prune
```

## License

MIT