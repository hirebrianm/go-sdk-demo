# go-sdk-demo

A minimal Go web application demonstrating
the use of the [Scribd Go SDK](https://github.com/scribd/go-sdk)
for logging and observability.
It implements a simple guest book with an HTML front end,
backed by a SQLite database.

I wanted to do a larger design implementing message queues,
load balancing and service mesh, but needed to stand this up
on the free tier of AWS.
This implementation is rudimentary in that it stands up
a Linux host and uses Docker to run a single image.

## Features

- SDK-powered structured logging via `github.com/scribd/go-sdk/pkg/logger`
- SDK request logging middleware via `github.com/scribd/go-sdk/pkg/middleware`
- Guest book sign-in with SQLite persistence (GORM)
- Graceful shutdown on SIGINT/SIGTERM
- Docker support with a multi-stage build (static binary, zero base image)
- Infrastructure-as-code via Terraform (AWS)

## Getting Started

### Prerequisites

- Go 1.26+
- [golangci-lint](https://golangci-lint.run/) (for linting)
- [gosec](https://github.com/securego/gosec) (for static security analysis)
- Docker (for container builds)

### Building and Running

First, download dependencies:

```bash
go mod download
```

Then build and run using one of the methods below.

#### Option 1: Native build (quick iteration)

```bash
# Build the binary
make

# Run it (listens on port 8080)
./go-sdk-demo
```

#### Option 2: Docker build (production-ready)

```bash
# Build the Docker image
make docker

# Run it
docker run -p 8080:8080 --rm go-sdk-demo:dev
```

#### Option 3: Quick run (builds on the fly)

```bash
go run ./cmd/go-sdk-demo
```

### Using the Makefile

This project uses a Makefile to standardise common development tasks.

| Target   | Description                                           |
|----------|-------------------------------------------------------|
| `native` | Build the binary locally (`./go-sdk-demo`).           |
| `docker` | Build a Docker image tagged as `go-sdk-demo`.         |
| `clean`  | Remove the compiled binary.                           |
| `lint`   | Run golangci-lint on all packages.                    |
| `gosec`  | Run gosec static analysis.                            |
| `all`    | Run `clean → lint → gosec → native → docker`.         |
| `help`   | Display this help message.                            |

**Examples:**

```bash
# Build the binary (default)
make

# Lint only
make lint

# Full CI-like build
make all

# Show all available targets
make help
```

Build version is injected at compile time
via `-ldflags`, set from the latest Git tag
(or `dev` if no tags exist).

The Docker image is built from `scratch` —
the binary is fully static with CGO enabled
for SQLite support.

### Terraform

Infrastructure for deploying to AWS is in the `terraform/` directory.

```bash
cd terraform
terraform init
terraform plan
terraform apply
```

## API

| Method | Path       | Description            |
|--------|------------|------------------------|
| `GET`  | `/`        | Guest book page        |
| `POST` | `/sign`    | Sign the guest book    |
| `GET`  | `/healthz` | Health check (200 OK)  |
