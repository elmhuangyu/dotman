# `dotman adopt` Design

## Goal
Move an existing regular file from the system (e.g. `~/.bashrc`) into a dotman module directory in the dotfiles repository and replace the original path with a symlink managed by dotman.

## CLI Interface
```bash
dotman adopt <target-path> --module <module-name>
```
- `<target-path>`: Path to an existing file on the system.
- `--module`, `-m`: Target module directory name under the dotfiles root (must already have a valid `Dotfile` with `target_dir`).

## Preconditions & Edge Cases
1. **Target does not exist**: Return an error.
2. **Target is already a symlink**:
   - If it already resolves to the expected destination in `<dotfiles>/<module>/<rel>`, treat as a no-op (and ensure state tracks it).
   - Otherwise, refuse with an error so dotman does not silently re-home or break another tool's symlink.
3. **Target is not a regular file** (e.g. directory, socket, FIFO): Refuse with an error, as dotman only manages file-level symlinks.
4. **Target outside module `target_dir`**: Compute `rel, err := filepath.Rel(module.TargetDir, absTarget)`. If `rel` escapes `target_dir` (`..`), refuse with an error.
5. **Destination already exists in module**: Refuse with an error so existing repository files are never overwritten.

## Atomicity & Rollback
1. **Copy to repo**: Copy `target` to `dest` (`<dotfiles>/<module>/<rel>`) preserving file mode (`0644`/`0755`, etc.). On failure, remove any partial `dest` and abort; `target` is untouched.
2. **Atomic symlink swap**: Create a temporary symlink in `filepath.Dir(target)` pointing to `dest`, then `os.Rename(tmpLink, target)`. On failure, remove `tmpLink` and `dest`; `target` is untouched.
3. **State update**: Acquire `LockStateFile`, load `state.yaml`, add the `link` mapping, and save. If saving state fails, roll back by removing the symlink at `target` and moving `dest` back to `target`.
