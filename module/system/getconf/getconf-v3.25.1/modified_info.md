# MODIFIED INFO

Modified version of `getconf` initially ported for musl-based Linux systems, with portability guards for other C libraries. <br>
Compiling the original `getconf.c` failed due to a missing `values.h` using the following flags:
```bash
clang \
    -O3 \
    -flto \
    -march=native \
    -fuse-ld=lld \
    -s \
    -fno-strict-overflow \
    -fno-delete-null-pointer-checks \
    -fstack-protector-strong \
    -D_FORTIFY_SOURCE=3 \
    -I . \
    getconf.c \
    -o getconf
```

```text
getconf.c:35:10: fatal error: 'values.h' file not
      found
   35 | #include <values.h>
      |          ^~~~~~~~~~
1 error generated.
```

After commenting out `#include <values.h>`, compilation failed on `confstr` and `_CS_PATH`:

```text
getconf.c:50:22: error: use of undeclared
      identifier '_CS_PATH'
   50 |   ...CONFSTR,   _CS_PATH                },
      |                      ^~~~~~~~
getconf.c:257:13: error: call to undeclared
      function 'confstr'; ISO C99 and later do not support implicit
      function declarations [-Wimplicit-function-declaration]
  257 |         if ((len = confstr((int)cp->value, NULL, 0)) == 0) goto error;
      |                    ^
2 errors generated.
```

Original code was kept in place (commented out rather than deleted). <br>
Compare [`getconf.c`](getconf.c) with [`getconf-mod.c`](getconf-mod.c).

Summary of modifications:
* Lines 36–38: Commented out the obsolete `values.h` include missing in the target sysroot.
* Lines 47–78: Added guards for `CONFSTR` and bit-width across glibc, musl, BSD, and Bionic.
* Lines 220–223: Normalized `LONG_BIT` handling across 32-bit and 64-bit targets.
* Lines 300–360: Added a tiered fallback for `CONFSTR` on Bionic/Termux targets.