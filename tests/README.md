# language tests

These files describe what crisp programs do, independent of how they are run.
The interpreter here and the one in BlackBoldOS both have to pass them, so a
change to the language starts with a case in one of these files.

Each case is a title, a program, and exactly what it prints:

```
=== title
print(1 + 1);
---
2
```

`<<< text` lines right after the title are fed to the program as input.
Programs that end in an error print it as their last line.
