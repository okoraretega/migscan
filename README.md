# migscan

A CLI that scans a directory of `.sql` migration files. It reads all `.sql` files, sorts them alphabetically, and displays their name, path, size, SHA-256 hash, and detected SQL operation type.

## Usage

```bash
go run . scan ./migrations
```

## Features

- Scans a directory for `.sql` files
- Sorts files alphabetically (deterministically)
- Computes SHA-256 hash for each file
- Detects the primary SQL operation: `CREATE_TABLE`, `ALTER_TABLE`, `DROP_TABLE`, or `UNKNOWN`

## Example output

```
Name | Path | Size | Operation
----------------------------
001_init.sql | ./migrations/001_init.sql | 1024 bytes | a94f3c1b... | CREATE_TABLE
002_users.sql | ./migrations/002_users.sql | 900 bytes | 12aa8e5d... | ALTER_TABLE
```
