# changelog

## 0.2.0 (2026-12-23)
- arrays: literals, `a[i]`, `a[i] = v`, push pop slice; `s[i]` on strings
- builtins: floor sqrt rand code char read write args sleep exit
- runtime errors say the line, parse errors report the real mistake once
- numbers print plainly, 1000000 instead of 1e+06; 1e5 literals; names like x1
- no more 1M loop budget, 10000 nested calls instead of 1000
- `!""` is true now, like `if ("")` always was
- return/break inside an operand or argument unwind instead of leaking a value
- assigning to a builtin's name shadows it instead of replacing it everywhere
- `crisp -` runs a program that comes through a pipe
- input() gives nil at the end of input and no longer loses piped lines
- fixed: two comment lines in a row, `let x;` `return;` and `;;` inside fn,
  `if (a) > 3`, missing } accepted silently, "line 0" errors, utf-8 strings,
  half characters in parse errors
- examples: game of life, mandelbrot, a list of notes in a file
- tests/*.txt describe the language, BlackBoldOS runs them too

## 0.1.0 (2026-09-09)
- functions, closures, recursion (+ depth guard)
- while, break/continue, if/else-if
- numbers, strings (escapes), bools, nil
- print len type str num clock input abs min max
- repl with multiline, :env, :quit, history file
- run .crisp files, --version
- line numbers in parse errors, arity checks

## earlier
- 2025-10: fixed * / precedence (was left-to-right)
- 2025-11: fixed calls never parsing (missing CALL precedence)
- 2025-12: env chain refactor (fixed scope leaks), short-circuit && ||
- 2026-01: string escapes, div-by-zero error, float modulo
- 2026-02: fixed fn equality, unterminated string error
- 2026-03: go tests added
