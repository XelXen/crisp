# crisp

a tiny interpreted programming language written in Go (stdlib only).
expression-oriented, curly braces, `fn` functions, closures, a repl.

```sh
go run . examples/fib.crisp   # run a file
go run .                      # start the repl
go test ./...                 # tests
```

## quick tour

```
let x = 2 + 3 * 4;            // 14, sane precedence
let name = "crisp";

if (x > 10) {
  print("big");
} else if (x > 5) {
  print("medium");
} else {
  print("small");
}

fn fib(n) {
  if (n < 2) { return n; }
  return fib(n - 1) + fib(n - 2);
}
print(fib(10));               // 55

let i = 0;
while (i < 5) {
  i = i + 1;
  if (i % 2 == 0) { continue; }
  if (i > 4) { break; }
}
```

## types

number (float64), string, bool, nil.
operators: `+ - * / %`, `< <= > >= == !=`, `&& || !` (short-circuit), unary `-`/`!`.
`+` concatenates strings. strings compare lexicographically.

## truthiness

`false` and `nil` are falsy. `0` and `""` are falsy too. everything else is truthy.

## scoping

- `let x = ...` (or bare `let x;` for nil) defines in the current scope.
- `x = ...` updates the nearest existing binding, else defines locally.
- functions capture their definition environment (closures, first-class).
- `break`/`continue` only in `while`; `return` only in `fn`.

## builtins

print, len, type, str, num, clock, input, abs, min, max.

## repl

multiline blocks, `:env` to list vars, `:quit` to leave.
history appended to `~/.crisp_history`.

## files + errors

`crisp prog.crisp` runs a file. parse errors carry line numbers,
runtime errors are values like `ERROR: division by zero`.
see CHANGELOG.md for history, LICENSE for MIT.
