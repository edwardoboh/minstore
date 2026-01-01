# minstore

A simple, lightweight key-value store written in Go that uses an append-only log file for persistence.

## Overview

minstore is a minimal implementation of a key-value database that stores data by appending key-value pairs as lines to a log file. Each entry is stored in a comma-separated format, making it easy to understand and debug.

## Features

- Simple key-value storage
- Append-only log file persistence
- Command-line interface
- No external dependencies
- Lightweight and easy to understand

## How It Works

The store uses a straightforward append-only log approach:

1. **Set Operation**: When you set a key-value pair, it appends a new line to the log file in the format `key,value`
2. **Get Operation**: When you retrieve a value, it scans through the entire log file and returns the most recent value for the given key
3. **Storage**: All data is persisted in a `store.log` file in the current directory

This design prioritizes simplicity over performance, making it an excellent educational example of how key-value stores work at a fundamental level.

## Installation

### Prerequisites

- Go 1.25.2 or higher

### Build from source

```bash
# Clone the repository
git clone https://github.com/edwardoboh/minstore.git
cd minstore

# Build the binary
make build

# Or build manually
go build -o minstore cmd/main.go
```

## Usage

### Set a key-value pair

```bash
./minstore set <key> <value>
```

Example:
```bash
./minstore set username john
./minstore set email john@example.com
```

### Get a value by key

```bash
./minstore get <key>
```

Example:
```bash
./minstore get username
# Output: john
```

### Updating values

To update a value, simply set it again with the same key. The get operation will return the most recent value:

```bash
./minstore set username jane
./minstore get username
# Output: jane
```

## Project Structure

```
minstore/
├── cmd/
│   └── main.go              # CLI entry point
├── internal/
│   ├── store/
│   │   └── store.go         # Core key-value store implementation
│   └── utils/
│       └── validation.go    # Input validation utilities
├── go.mod                   # Go module definition
├── makefile                 # Build automation
└── store.log                # Data file (created automatically)
```

## Development

### Run without building

```bash
make run
# Or
go run cmd/main.go <command> <args>
```

### Build the project

```bash
make build
```

## Limitations

- The entire log file is scanned on every read operation (O(n) complexity)
- No data compaction or garbage collection
- Keys and values cannot contain commas
- Not suitable for production use or large datasets
- No concurrent access protection

## License

This is an educational project demonstrating basic key-value store concepts.
