# Findings

Every problem envcharter reports has a code. Codes are stable, so you can search for them and rely on them in scripts.
**`E-` codes are errors** and make `check` and `lint` fail. **`W-` codes are warnings**, which fail only with
`--strict`. No finding shows a value.

```text
api.env:17: E-SAME DATABASE_URL: does not match db.env:URL
└ file:line └ code └ key         └ what is wrong
```

## Something is missing

### `E-NOFILE`

**The env file a spec describes does not exist.** Run `envcharter generate`. If this machine is not supposed to have it,
use `envcharter check --skip-absent`.

### `E-MISSING`

**A key is declared in the spec and absent from the env file.** Often a key a teammate added. Run `envcharter generate`
to add it, or mark it `required=false` if it is optional.

### `E-TOKEN`

**A `<CHANGE_ME>` placeholder is still there.** Run `envcharter generate`, then `envcharter fill`.

### `W-SUPPLY`

**A placeholder is still there, and only a person can supply the value.** Run `envcharter fill`. If you do not use the
feature, empty the value: a `user-supplied` key may be empty.

### `E-EMPTY`

**The value is empty.** Give it one, or add `nullable` to the spec if empty is fine.

## The value is wrong

### `E-LEN`

**Too short, too long, or not the exact length.** The message says what is expected and what it is. Look for a space or a
quote that was copied along.

### `E-TYPE`

**The value does not have the declared `type`.** For `base-url`, usually a slash at the end.

### `E-ONE-OF`

**Not one of the allowed values.** The message lists them. Upper and lower case differ.

### `E-POLICY`

**The value breaks its `policy`.** For `strong-password`, the message says what there is too little of. A generated
value always passes.

### `E-FIXED`

**The value differs from the one the spec pins.** Put the spec's value back. If it really is a setting, remove `fixed`
from the spec.

### `E-PARSE`

**Env file readers disagree about this line**, so your program may receive something else than what you see. Usually a
`$`, a `#`, or a backslash. Put the value in single quotes. See
[Values that change on the way](../guide/safe-values.md).

## Values that belong together

### `E-SAME`

**A copy does not match its source**, or does not contain it. Find out which of the two is right before you change
anything. To take the source's value, put the placeholder back and run `envcharter generate`.

With "cannot read", the source file or key does not exist on this machine.

### `E-DIFF`

**Two values that must differ are equal.** Give one of them a new value.

### `E-REF`

**A reference names a key that the other spec does not declare.** Look for a typo, or a key that was renamed.

### `W-REF`

**A reference names a file that no spec describes**, so the key cannot be checked. Check the path: it starts from the
folder of the env file, and names the env file, not the spec. Otherwise, write a spec for that file.

### `E-LAYER`

**A key repeats the value of the file it is [layered on](../guide/layers.md).** Remove it. If the two must differ, add
`differs-from=`.

## The spec is wrong

### `E-SPEC`

**The spec is malformed or contradicts itself**, so the key cannot be checked. The message says why:

- an unknown directive, or one without its value
- two rules that [cannot be combined](directives.md#what-cannot-be-combined)
- a `# @env` line with no key below it
- an empty default without `nullable` or `user-supplied`
- `same-as` references that form a circle

## Worth a look

### `W-DRIFT`

**The value differs from the spec's default.** That is allowed, and often intended. It tells you when a default changed
in the spec and your file kept the old one.

### `W-ORPHAN`

**A key in the env file is not in the spec.** Either it is no longer used, or someone forgot to declare it.

### `W-DUPLICATE`

**A key is assigned twice.** The last one wins. Delete the other.

### `W-SYNTAX`

**A line is not `KEY=value`, and is ignored.** Often a space around `=`.
