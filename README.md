# migscan

A CLI that scans a directory of `.sql` files. It reads the directory, sorts files deterministically, and prints each file's name, size, and SHA-256 hash.

## Usage

```bash
migscan ./migrations
```

## Example output

```
001_init.sql      1.2KB   a94f3c…
002_users.sql     900B    12aa8e…
```
