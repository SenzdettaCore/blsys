// https://github.com/SenzdettaCore/blsys

package cat

import (
    "fmt"
    "unicode"
)

func formatNonPrintable(r rune) string {
    if r == '\n' || r == '\t' {
        return string(r)
    }

    if r == 0x7f {
        return "^?"
    }

    if r < 0x20 {
        return fmt.Sprintf(
            "^%c",
            rune(r+'@'),
        )
    }

    if !unicode.IsPrint(r) {
        if r <= 0xffff {
            return fmt.Sprintf(
                "\\u%04x",
                r,
            )
        }

        return fmt.Sprintf(
            "\\U%08x",
            r,
        )
    }

    return string(r)
}

// Copyright (c) 2026 Senzdetta