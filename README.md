# crisp

a tiny interpreted programming language written in Go (stdlib only).
expression-oriented, curly braces, `fn` functions, closures, a repl.

```sh
go run . examples/fib.crisp   # run a file, there are more in examples/
go run .                      # start the repl
echo 'print(1 + 2);' | go run . -   # run what comes through a pipe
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

let langs = ["go", "rust"];
push(langs, "crisp");
langs[0] = "c";
print(langs, len(langs));     // ["c", "rust", "crisp"] 3
print("crisp"[0]);            // c
```

## types

number (float64), string, bool, nil, array, functions.
operators: `+ - * / %`, `< <= > >= == !=`, `&& || !` (short-circuit), unary `-`/`!`.
`+` concatenates strings. strings compare lexicographically.

arrays grow with `push` and are shared, not copied: after `let b = a` both names
mean the same array. `a[i]` starts at 0. strings index by character and can't be
changed in place. escapes: `\n \t \r \" \\` and `\e` for terminal colors.

## truthiness

`false` and `nil` are falsy. `0` and `""` are falsy too. everything else is truthy.

## scoping

- `let x = ...` (or bare `let x;` for nil) defines in the current scope.
- `x = ...` updates the nearest existing binding, else defines locally.
- functions capture their definition environment (closures, first-class).
- `break`/`continue` only in `while`. `return` leaves the `fn`, or the program.
- builtins sit outside the global scope: `let len = 3` shadows one, nothing changes it.

a function gives back its last value when it has no `return`.

## builtins

| | |
|---|---|
| `print(a, b)` `input(prompt)` | `input` gives nil when the input ends |
| `str(x)` `num(x)` `type(x)` | |
| `len(x)` `slice(x, from, to)` | strings and arrays, `to` is optional and not included |
| `push(a, x)` `pop(a)` | change the array, `pop` gives nil when it is empty |
| `code("a")` `char(97)` | character to number and back |
| `abs` `floor` `sqrt` `min` `max` `rand()` | `rand` is in 0..1 |
| `read(path)` `write(path, text)` | nil / false when it didn't work |
| `clock()` `sleep(seconds)` `args()` `exit(code)` | |

## repl

multiline blocks, `:env` to list vars, `:quit` to leave.
ctrl-c stops running code, at the prompt it quits.
history appended to `~/.crisp_history`.

## files + errors

`crisp prog.crisp a b` runs a file, `args()` is then `["a", "b"]`.
both kinds of errors carry line numbers:

```
parse error: line 3: expected ) after arguments, got ;
ERROR: division by zero (line 7)
```

## tests

`tests/*.txt` says what the language does, one small program per case with the
exact output, see `tests/README.md`. [BlackBoldOS](https://github.com/XelXen/BlackBoldOS)
has its own crisp interpreter and runs the same files.

see CHANGELOG.md for history, LICENSE for MIT.
