# gat

`gat` is a tool like `cat` with support for common compressed files (gzip, bzip2, zstd).

## Usage

Print a file:
```sh
gat go.mod
```

Detect file type and decompress file:
```sh
gat access.log.1.gz
```

Print multiple files:
```sh
gat file.gz file2.bz2 file3.zst
```

## Installation

```sh
go install github.com/johnroyer/gat@latest
```

## TODO
- zip support