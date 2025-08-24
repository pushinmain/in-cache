# incache

High-performance in-memory key-value store implemented in Go.

## Features

- **Fast Operations**: SET, GET, DEL commands with O(1) average complexity
- **Robin Hood Hashing**: Uses Robin Hood hashmap for optimal collision resolution and cache efficiency
- **Partitioned Storage**: Automatic key partitioning for improved performance
- **Query Parser**: Built-in command parsing and validation
- **Structured Logging**: Comprehensive logging with Zap

## Architecture

- `cmd/` - Application entry point
- `internal/storage/` - Storage layer with pluggable engines
- `internal/compute/` - Query parsing and command processing
- `internal/storage/engine/cache/` - Robin Hood hashmap implementation

## Usage

The cache supports standard key-value operations:

```
SET key value
GET key
DEL key
```

## Implementation Details

The core storage engine uses a Robin Hood hashmap implementation that minimizes probe distances and provides excellent performance characteristics for both successful and failed lookups. Each element stores its probe distance from the ideal hash position, allowing for efficient collision resolution through strategic element displacement.
