# xxd-go

A cross-platform implementation of `xxd` written in Go, with the goal to match native `xxd` usage and output as closely as possible, including dump and revert modes.

## Releases

Latest binaries are available on the [releases page](https://github.com/coalaura/xxd/releases/latest).

## Usage

`xxd [options] [infile [outfile]]`

- If `infile` is omitted or `-`, input is read from stdin.
- If `outfile` is omitted or `-`, output is written to stdout.

Examples:
- `xxd file.bin`
- `xxd -r dump.hex out.bin`
- `xxd -p file.bin`
