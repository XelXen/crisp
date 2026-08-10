# crisp

a tiny interpreted language. expression-oriented, curly braces, `fn` functions.

```sh
go run . examples/fib.crisp
```

## quick tour

```
let x = 2 + 3 * 4;
if (x > 10) { print("big"); } else { print("small"); }

fn fib(n) {
  if (n < 2) { return n; }
  return fib(n - 1) + fib(n - 2);
}
print(fib(10)); // 55

let i = 0;
while (i < 5) { i = i + 1; }
```

## types

number (float), string, bool, nil. `+ - * / %`, comparisons,
`&& || !`, `== !=`.

## builtins

print, len, type, str, num, clock, input.

repl: `go run .` then type. multiline blocks supported, `:quit` to leave.

## truthiness

`false` and `nil` are falsy. `0` and `""` are falsy too. everything else is truthy.

## scoping

- `let x = ...` always creates a binding in the current scope.
- `x = ...` updates the nearest existing binding, or creates one if missing.
- functions capture their definition environment (closures).
- `break` / `continue` only work inside `while`. `return` only inside `fn`.

## control flow

```
let i = 1;
while (i <= 10) {
  if (i % 2 == 0) { print(i); }
  i = i + 1;
}

let n = 0;
while (true) {
  n = n + 1;
  if (n >= 3) { break; }
}
```

## functions

```
fn add(a, b) { return a + b; }

// closures capture their environment
fn counter() {
  let n = 0;
  fn inc() { n = n + 1; return n; }
  return inc;
}
let c = counter();
print(c()); // 1
print(c()); // 2
```

note: `x = ...` with no existing binding defines it in the current scope.
