# History rewrite, 2026-12-14

All branches and local tags were rewritten to replace a local home-directory
path with the generic `/Users/dev`. Nothing else in history changed. Commit IDs
from the first affected commit (2026-10-02) onward differ.

Planning records that cite hosted CI runs, their logs and their receipts still
name the old commit IDs, because GitHub ran those IDs. Content hashes recorded
in historical audits may not match the rewritten files. IDs and hashes that
code or tests look up were updated. The old-to-new commit map is kept outside
the repository.
