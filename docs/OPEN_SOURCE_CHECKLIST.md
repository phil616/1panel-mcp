# Open Source Release Checklist

Use this checklist before pushing the repository to GitHub.

## Required

- Initialize Git in this directory if this project will be published as its own repository.
- Do not initialize or push the parent directory unless you have separately reviewed `../test_instance_data`.
- Run `go test ./...`.
- Confirm `bin/` and other build outputs are not staged.
- Confirm `.env`, `.env.*`, `test_instance_data`, certificates, and private keys are not staged.
- Rotate any 1Panel or DNS credentials that were ever committed to another repository or shared outside your machine.
- Enable GitHub secret scanning and Dependabot alerts after publishing.

## Git LFS

Git LFS is configured through `.gitattributes` for archives, release binaries, images, and PDF documents. Build outputs under `bin/` are ignored and should normally be attached to GitHub Releases instead of committed.

After `git init`, run:

```bash
git lfs install
git lfs track
```

Then inspect the result:

```bash
git status --short
git check-attr -a -- '*.zip' '*.png' '*.exe'
```

## Secret Scan

Run a local scan before the first push:

```bash
rg -n --hidden -S "(?i)(api[_-]?key|access[_-]?token|secret|password|passwd|token|authorization|bearer|private[_-]?key|BEGIN (RSA|OPENSSH|EC|DSA|PRIVATE) KEY|AKIA[0-9A-Z]{16}|AIza[0-9A-Za-z_-]{35}|sk-[A-Za-z0-9]{20,})" .
```

Review every hit manually. Expected hits include code identifiers and documentation placeholders; unexpected hits should be removed and the affected credential rotated.
