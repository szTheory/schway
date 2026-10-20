# G-40-1 diagnostic review evidence

Captured: 2026-10-20T15:51:42.617684+00:00
CLI binary: /tmp/schway40-g40-1-cli-20261020
Glow: /opt/homebrew/bin/glow (glow version 2.1.2)

These are fresh short multiline `schway check` samples and their human-facing outputs.
The source and marker rows are at most 60 ASCII columns. Transcript paths replace only
the temporary directory prefix `/var/folders/f3/f0clj9rd2zb85n2c849wcsrc0000gn/T/schway40-g40-1-nt00rtcl` with `<fixture-dir>`; all other CLI output is retained.
The checked correction binds 7 first; the fixed Count/value text is explicitly an example.

## Samples

### missing-fields

**Source files**

`main.schway`

```text
module phase40.uat_missing
export {}
record Pair {
  first: U64
  second: U64
}
fn main(input: U64) -> Pair {
  let pair = Pair { first: input }
  pair
}
```

**Raw CLI output** (only the temporary directory prefix is shortened)

```text
result:28aed8b2b28b3be495b35f2e check invalid
diagnostic:5718b39e27359647901add69 check.product_missing_fields [123:127] <fixture-dir>/missing-fields/main.schway:8:14: constructor is missing declared fields: second
  let pair = Pair { first: input }
             ^~~~
metrics elapsed_ns=0 peak_rss=unavailable output_bytes=405 recomputed_work=69
```

### unknown-projection

**Source files**

`main.schway`

```text
module phase40.uat_projection
export {}
record Count { value: U64 }
fn main(input: U64) -> U64 {
  let count = Count { value: input }
  let result = count.typo
  result
}
```

**Raw CLI output** (only the temporary directory prefix is shortened)

```text
result:3282378dd1ea2bd1c945e981 check invalid
diagnostic:4bd3a4ecaef8f722503b292c check.product_projection [155:159] <fixture-dir>/unknown-projection/main.schway:6:22: record "Count" has no field "typo"; select a declared field (fields: value)
  let result = count.typo
                     ^~~~
metrics elapsed_ns=0 peak_rss=unavailable output_bytes=433 recomputed_work=75
```

### unsupported-constructor

**Source files**

`main.schway`

```text
module phase40.uat_constructor
export {}
record Count { value: U64 }
fn main(input: U64) -> Count {
  let count = Count { value: 7 }
  count
}
```

**Raw CLI output** (only the temporary directory prefix is shortened)

```text
result:bfb2806be931addfbadb3fd3 check invalid
diagnostic:aa5c72293efd759edd8fec65 surface.unsupported_product_form [129:130] <fixture-dir>/unsupported-constructor/main.schway:5:30: Use bound U64 locals. Example: record Count { value: U64 } let value = 7 let count = Count { value: value }
  let count = Count { value: 7 }
                             ^
metrics elapsed_ns=0 peak_rss=unavailable output_bytes=490 recomputed_work=62
```

### hidden-type-import

**Source files**

`main.schway`

```text
module phase40.uat_hidden
import lib.count {
  type Count
  fn make_count
}
export {}
fn main(input: U64) -> U64 {
  let count = make_count(input)
  let value = count.value
  value
}
```

`lib/count.schway`

```text
module lib.count
export { fn make_count }
record Count { value: U64 }
fn make_count(input: U64) -> Count {
  let count = Count { value: input }
  count
}
```

**Raw CLI output** (only the temporary directory prefix is shortened)

```text
result:c1525a3fbfb627a5448d97de check invalid
diagnostic:1603885240953f6634936bfb module.not_exported [47:57] <fixture-dir>/hidden-type-import/main.schway:3:3: module lib.count does not export type "Count"
  type Count
  ^~~~~~~~~~
metrics elapsed_ns=0 peak_rss=unavailable output_bytes=370 recomputed_work=138
```

### bound-local-correction

**Source files**

`main.schway`

```text
module phase40.uat_bound
export {}
record Count { value: U64 }
fn main(input: U64) -> Count {
  let value = 7
  let count = Count { value: value }
  count
}
```

**Raw CLI output** (only the temporary directory prefix is shortened)

```text
result:2c7c14859212f6f412f860f0 check pass module=s1:phase40.uat_bound:module:phase40.uat_bound
metrics elapsed_ns=0 peak_rss=unavailable output_bytes=174 recomputed_work=79
```

