# Herd

A GPU-aware distributed job scheduler written in Go.

Herd uses gRPC for communication and Docker for job execution.
Workers allocate whole GPUs using NVIDIA CDI device identifiers.

## Requirements

- Go
- Docker
- NVIDIA Container Toolkit (GPU workers)

## Usage

Start the worker:

go run ./daemon

Start the scheduler:

go run ./scheduler 127.0.0.1:6767

Submit a job:

go run ./client IMAGE [GPUS]

The GPU count defaults to zero. Images must already exist on the worker.

Remote workers can be reached through SSH port forwarding.

## Design

The scheduler uses first-fit placement. Workers track GPU allocations
through Docker container labels. Jobs are rejected when resources are
unavailable.

Herd assumes exclusive management of GPU jobs on each worker. It does
not provide job queuing or authentication. Services bind to loopback.

## Development

go test -race ./...

Regenerate protobuf bindings:

protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative proto/scheduler.proto
