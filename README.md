# sysdeps

Point it at a binary tree, get the shared libraries each ELF pulls in. No cgo,
no external scanners, just debug/elf.

## Quick start

    go build -o sysdeps .
    ./sysdeps bin/ --missing-only

From source:

    git clone https://github.com/avleri4/sysdeps
    cd sysdeps && go build -o sysdeps .

## Flags

| flag | default | meaning |
| --- | --- | --- |
| `--missing-only` | false | drop rows whose library resolved |
| `--json` | false | machine-readable output |
| `--all-files` | false | inspect every regular file, not just +x |
| `--search` | empty | extra dirs, comma separated |
| `--strict` | false | exit 1 when anything is missing |

Search order: `/lib`, `/usr/lib`, `/lib64`, `/usr/lib64`, `/usr/local/lib`,
then `LD_LIBRARY_PATH` / `DYLD_LIBRARY_PATH`, then `--search` entries.

## Output

    $ sysdeps ./bin
    BINARY    LIBRARY       STATUS
    demo      libc.so.6     ok
    demo      libssl.so.3   missing
    worker    libc.so.6     ok

JSON mode wraps the same rows plus a summary:

    $ sysdeps ./bin --json --missing-only
    {
      "dependencies": [
        { "binary": "bin/demo", "lib": "libssl.so.3", "found": false }
      ],
      "summary": { "binaries": 1, "links": 1, "missing": 1 }
    }

Exit codes: `0` clean run, `1` runtime failure or `--strict` hit, `2` bad usage.

## Tests

    go test ./...

ELF checks skip on hosts where the test binary is not an ELF object.
