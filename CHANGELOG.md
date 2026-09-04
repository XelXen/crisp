# changelog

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
