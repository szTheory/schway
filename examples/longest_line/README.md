# `wc` and `longest_line`

This example is a local, reproducible demonstration of Schway's bounded file
application route. The two entry files are siblings and import one shared
`lib.scan` module. The scanner reads raw bytes once and returns the flat
`ScanStats` product with fields `lines`, `words`, `bytes`, and
`longest_line_bytes`. The `wc` entry imports the defining `ScanStats` type and
projects the required U64 fields into local bindings; `longest_line` selects
`longest_line_bytes`. The finite
application route supports helper loops inside the shared scanner. Entry
loops and branches, extra scalar or foreign calls, output while a file owner is
live, views after release, and nested or authority-bearing products remain
outside the compiler's current staging boundary.

The byte profile is deliberately specific: ASCII bytes 9–13 and 32 are
whitespace, only LF bytes count lines, and raw bytes, including NUL and non-ASCII
values, are counted without decoding. These examples do not claim POSIX, Unicode,
or locale `wc` behavior. This is a binding-specific 65,536-byte input cap. The
`wc` output has a conservative bound of at most 18 bytes for its three decimal fields and LF;
the 65,536-byte application-output cap applies to application output.

U64 values retain the legacy implicit decimal-plus-LF output. `Unit` values
have no implicit output or LF: the `wc` entry explicitly writes its bytes.
The compiler-generated release happens before output. The specified
file outcomes are exact: unavailable input returns status 65, empty stdout,
and `FileError.FileUnavailable` followed by LF; an input over the cap returns
status 65, empty stdout, and `FileError.FileTooLarge` followed by LF. On an
output cap or transport failure, already accepted stdout bytes are not rolled
back and the application does not replay the effect. Native `wc` performs
its final flush and reports a flush failure. Native `longest_line`, which uses
the implicit U64 output, does not check that write: it can exit 0 after stdout
refused the bytes, where the interpreter exits 3. There is no transactional stdout
guarantee, and the release-before-output route does not promise cleanup on
arbitrary abort-like defects before release.

The signal observations below describe their tested boundaries. A direct
generated native child with SIGPIPE ignored observes EPIPE, exits 3, and emits
`schway: unable to write application output` followed by LF. With the default
disposition, the native child terminates by SIGPIPE. The Go 1.24 public CLI
resets an inherited ignored SIGPIPE; both default and ignored public-CLI cases
therefore exit normally with status 141 and no new application diagnostic. A
raw child signal is distinct from the capture wrapper's 125 status. These
observations do not promise a signal policy for arbitrary launchers or hosts.

## Run the guide

Run these commands from the repository root. Build products, fixtures, and
temporary source variants live under ignored paths. `git check-ignore` can
confirm the generated paths, and the executable guide test also checks that
they do not enter the tracked-source copy.

```sh doc-test=setup name=cli
GOCACHE=/tmp/ai-lang-verification-gocache go build -o ./schway ./cmd/schway
```

```sh doc-test=setup name=directory
mkdir -p .schway/longest-line/inputs .schway/longest-line/lib
```

```sh doc-test=setup name=input
printf 'a b\n' > .schway/longest-line/inputs/input.bin
```

```sh doc-test=setup name=empty
: > .schway/longest-line/inputs/empty.bin
```

```sh doc-test=setup name=over-cap
dd if=/dev/zero of=.schway/longest-line/inputs/over-cap.bin bs=65537 count=1
```

```sh doc-test=setup name=consumer
cp examples/longest_line/lib/scan.schway .schway/longest-line/lib/scan.schway
```

```sh doc-test=setup name=refused-source
sed 's/stats.bytes/stats.missing/' examples/longest_line/wc.schway > .schway/longest-line/wc-refused.schway
```

```sh doc-test=setup name=corrected-source
sed 's/stats.missing/stats.bytes/' .schway/longest-line/wc-refused.schway > .schway/longest-line/wc-corrected.schway
```

Build each native application with the same checked file bindings manifest:

```sh doc-test=build app=wc
./schway build examples/longest_line/wc.schway --manifest examples/longest_line/file_bytes.bindings.json --output .schway/longest-line/wc
```

```sh doc-test=build app=longest_line
./schway build examples/longest_line/longest_line.schway --manifest examples/longest_line/file_bytes.bindings.json --output .schway/longest-line/longest_line
```

The command examples below use `PATH` to stand for the fixture path shown in
the result table. Each listed tuple applies independently to both interpreter
and native execution.

```sh doc-test=run app=wc engine=interpreter
./schway run --engine=interpreter examples/longest_line/wc.schway -- PATH
```

```sh doc-test=run app=wc engine=native
./schway app run .schway/longest-line/wc -- PATH
```

```sh doc-test=run app=longest_line engine=interpreter
./schway run --engine=interpreter examples/longest_line/longest_line.schway -- PATH
```

```sh doc-test=run app=longest_line engine=native
./schway app run .schway/longest-line/longest_line -- PATH
```

| Input | Fixture | `wc` `(status, stdout, stderr)` | `longest_line` `(status, stdout, stderr)` |
| --- | --- | --- | --- |
| `input` | `.schway/longest-line/inputs/input.bin` | `(0, "1 2 4\n", "")` | `(0, "3\n", "")` |
| `empty` | `.schway/longest-line/inputs/empty.bin` | `(0, "0 0 0\n", "")` | `(0, "0\n", "")` |
| `missing-file` | `.schway/longest-line/inputs/missing.bin` | `(65, "", "FileError.FileUnavailable\n")` | `(65, "", "FileError.FileUnavailable\n")` |
| `over-cap` | `.schway/longest-line/inputs/over-cap.bin` | `(65, "", "FileError.FileTooLarge\n")` | `(65, "", "FileError.FileTooLarge\n")` |

`input.bin` contains exactly `a`, SPACE, `b`, LF. The missing file is
intentionally not created. The over-cap fixture contains 65,537 zero bytes.

## Check and repair a refused projection

The tracked `wc` source uses the accepted `ScanStats.bytes` projection:

```sh doc-test=check example=accepted
./schway check examples/longest_line/wc.schway
```

The next setup command creates a neighboring form with an unknown field. Its
diagnostic points at `missing`, and the correction below changes only that
field to the actual `ScanStats.bytes` projection:

```sh doc-test=check example=refused
./schway check .schway/longest-line/wc-refused.schway
```

```sh doc-test=check example=corrected
./schway check .schway/longest-line/wc-corrected.schway
```

The guide test copies only `git ls-files` inputs, then executes every marked
command, both utilities on both engines, and each file-error case. It compares
the literal tuples above, verifies the refused and corrected checks, checks
that generated paths are ignored, and confirms the tracked-source hashes do
not change. This local run is not timing or performance evidence and is not
the final macOS/Linux host matrix; those remain owned by Phase 42.
