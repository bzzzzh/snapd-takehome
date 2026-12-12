# Exercise 2: Shred function in Go

`Shred(path)` overwrites a file three times with random bytes, then deletes it. It works with bytes, so the file does not need to contain text.

## How to run the tests

With Go 1.22 or later installed, run this from this folder:

```bash
go test -v -count=1 ./...
```

There is no separate `main()` function. The tests call `Shred()` directly and use temporary files.

## How it works

The function checks that the path is a regular file, opens it without truncating it, and records its size. It also checks that the opened file matches the file checked before opening.

For each of the three passes, it moves back to the start, writes the original number of bytes using `crypto/rand`, and calls `Sync()`. It then checks that the file size has not changed. The data is streamed, so the whole file does not need to fit in memory.

Before deleting the path, it checks that the path still refers to the opened file. It then closes the file and removes it. Errors are returned to the caller.

## Tests

The five implemented tests cover:

- A binary file: the function succeeds and the file is removed.
- An empty file: the function succeeds and the file is removed.
- A missing file: the function returns an error.
- A directory: the function returns an error and leaves the directory in place.
- A symbolic link: the function returns an error and leaves the target's contents unchanged.

All five passed in my Ubuntu 24.04 WSL environment. These tests check deletion and rejected inputs; they do not directly verify the data written during each of the three passes.

Other cases I would test include an empty path, permission errors, a full disk, large files, hard links, concurrent changes, and failures when writing, syncing, closing, or deleting. These are not implemented yet. Some require a controlled test setup to trigger the failure reliably.

## Uses and limitations

This could be used to clean up temporary files containing sensitive data. It is simple and uses little memory, but overwriting the file three times takes longer than normal deletion.

It is not a guarantee of physical erasure. SSD wear leveling and filesystems that keep old data can leave previous contents on storage. Snapshots and backups may also keep copies. Removing this path does not remove other hard links to the same file.

I assume no other process changes or renames the file while this function runs. The checks catch some changes but do not make the operation safe against all concurrent changes. If an overwrite or sync fails, the function returns without deleting the path, but some contents may already have changed.

For stronger protection, I would use encryption from the start and an appropriate key-management or storage-erasure process.
