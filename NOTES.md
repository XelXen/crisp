# notes

2025-10-11: noticed 2 + 3 * 4 gives 20 instead of 14. precedence is wrong.
parser just goes left to right. need precedence climbing like in the book.
FIXED 2025-10-12 with pratt parser.

2025-10-25: modulo with negatives looks off (-5 % 2 gives -1 ok? check later).
strings == works. need if/else next.

2025-11-01: nested if-else binds to nearest if now. had a bug where `if a { } if b { } else { }` attached else wrong. fixed by peeking ELSE only right after conseq block.

2025-11-29: FIBONACCI RUNS!!! fib(10)=55. recursion works. so happy.

2025-11-30: hmm, `let x = 1; fn f() { x = 99; }` overwrites global x. is that intended? also vars declared inside fn leak out? need real env chain.

2025-11-30 late: OMG function calls were never parsed! `print(1+2)` just evaluated 3 and printed via repl echo. LPAREN had no precedence so the pratt loop never fired. added CALL precedence. fib ACTUALLY runs now (fib(10)=55 verified).

2025-12-07: closures work! inner captures x from outer. env chain for the win.

2026-03-14: let always defines locally, plain `=` updates nearest existing binding. shadowing works as expected.

2026-05-09: confirmed fns return last value without explicit return. nice.

2026-08-22: ran every example file end-to-end. all green: hello, fn, fib(10)=55, closure=15, loop=5/25, fizzbuzz, scope, vars, prime, implicit.

2026-09-09: crisp 0.1.0. started as a hello-world a year ago, now it does fibonacci, closures, fizzbuzz. tiny but mine.
