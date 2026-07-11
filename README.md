# sysdeps

Point it at a binary tree, get the shared libraries each ELF pulls in.

    go build -o sysdeps .
    ./sysdeps bin/ --missing-only
