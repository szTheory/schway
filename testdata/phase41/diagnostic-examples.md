# Unit file-output diagnostic examples

These examples use the current bounded `PathToken -> Unit` file route. The
checker reports byte spans and a short source snippet for each refused form.
The test executes each refusal and its correction through `schway check`.

The common entry imports the consumer's defining product type and function,
acquires one owner, borrows one view, calls one consumer, projects its fields,
then writes explicitly. The compiler-generated release occurs before the explicit writes.
`Unit` has no implicit value serialization or newline.

```schway
module app.main

import lib.scan {
  type Stats
  fn scan
}

export {}

foreign C {
  fn schway_file_bytes_acquire(
    path: PathToken
  ) -> FileBytes {
    unwind: forbidden
    nonlocal_exit: forbidden
    mode: "acquire"
    abi: schway_file_bytes_acquire_fn
    allocator: "libc_malloc"
    release: "schway_file_bytes_release"
    fails: FileError
  }
  fn schway_file_bytes_view(
    owner: FileBytes
  ) -> ByteView {
    unwind: forbidden
    nonlocal_exit: forbidden
    mode: "borrow"
    abi: schway_file_bytes_view_fn
  }
  fn schway_file_bytes_release(
    owner: FileBytes
  ) -> Unit {
    unwind: forbidden
    nonlocal_exit: forbidden
    mode: "consume"
    abi: schway_file_bytes_release_fn
    allocator: "libc_malloc"
  }
}

data FileError =
  | FileTooLarge
  | FileUnavailable
  | AllocFailed

fn main(path: PathToken) -> Unit {
  let owner = try schway_file_bytes_acquire(path)
  let view = schway_file_bytes_view(owner)
  let stats = scan(view)
  let value = stats.amount
  write_u64(value)
  write_newline()
}
```

The consumer module used by the clean cases is:

```schway
module lib.scan

export {
  type Stats
  fn scan
}

record Stats {
  amount: U64
}

fn scan(bytes: ByteView) -> Stats {
  let amount = byte_len(bytes)
  let stats = Stats { amount: amount }
  stats
}
```

The code and source location below are the public `check` result. Corrections
are checked by the same CLI test; `check pass` is the observed corrected result.

### missing-imported-type

`module.product_type_import` at `main.schway:49:15`, bytes `[949:953]`:

```schway
  let stats = scan(view)
              ^~~~
```

Minimal correction: add `type Stats` to the `lib.scan` import.
Accepted correction: `check pass`.

### incorrect-imported-type

`module.not_exported` at `main.schway:4:3`, bytes `[37:48]`:

```schway
  type Hidden
  ^~~~~~~~~~~
```

The diagnostic says module `lib.scan` does not export type `Hidden`.
Minimal correction: replace `type Hidden` with `type Stats`.
Accepted correction: `check pass`.

### unknown-projection

`check.file_bytes_owner_product_projection` at `main.schway:50:21`,
bytes `[986:991]`:

```schway
  let value = stats.missing
                    ^~~~~~~
```

The token `missing` is not a declared `Stats` field.
Minimal correction: project `stats.amount`.
Accepted correction: `check pass`.

### non-u64-projection

`check.product_field_type_unsupported` at `lib/scan.schway:10:10`,
bytes `[90:94]`:

```schway
  ready: Bool
         ^~~~
```

This route requires every declared product field to be `U64`.
Minimal correction: declare `ready: U64` before projecting `stats.ready`.
Accepted correction: `check pass`.

### pre-release-write

`check.file_bytes_owner_effect_closure` at `main.schway:49:15`,
bytes `[961:965]`:

```schway
  let stats = scan(view)
              ^~~~
```

The reachable consumer helper writes before the compiler-generated release.
Minimal correction: remove the output-producing helper path from the reachable `scan` body.
Accepted correction: `check pass`.

### hidden-helper-effect

`check.file_bytes_owner_effect_closure` at `main.schway:49:15`,
bytes `[961:965]`:

```schway
  let stats = scan(view)
              ^~~~
```

Here `scan` reaches `announce`, which reaches an output-writing helper.
Minimal correction: remove the output-producing helper path from the reachable `scan` body.
Accepted correction: `check pass`.

### entry-loop

`check.file_bytes_owner_shape_unsupported` at `main.schway:51:3`,
bytes `[1001:1043]`:

```schway
  while value < 1 {
  ^~~~~~~~~~~~~~~~~ [continues]
    write_u64(value)
  }
```

The entry route does not admit entry-level `while` control flow.
Minimal correction: remove the entry loop.
Accepted correction: `check pass`.

### entry-branch

`check.file_bytes_owner_shape_unsupported` at `main.schway:51:3`,
bytes `[1001:1071]`:

```schway
  if value < 1 {
  ^~~~~~~~~~~~~~ [continues]
    write_u64(value)
  } else {
    write_newline()
  }
```

The entry route does not admit entry-level `if` control flow.
Minimal correction: remove the entry branch.
Accepted correction: `check pass`.

### extra-call

`check.file_bytes_owner_product_projection` at `main.schway:55:18`,
bytes `[1057:1062]`:

```schway
  let adjusted = tweak(value)
                 ^~~~~
```

After the consumer call, a binding may only project a declared `U64` field.
At least one projection is required, and each field appears at most once.
Minimal correction: remove the extra call and write the projected value.
Accepted correction: `check pass`.

These diagnostics describe current checker staging limits. A helper may loop
where the helper route admits it; entry control flow and extra entry calls stay
refused in this route. The consumer's record must be imported and flat `U64`.
The route needs at least one `U64` field projection, each field at most once,
and explicit writes after generated release.
It does not promise cleanup on arbitrary abort-like defects.
