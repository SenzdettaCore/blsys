// https://github.com/SenzdettaCore/blsys

package cat

import (
    "strings"
)

func transformLine(
    line string,
    hasNewline bool,
    opts showOptions,
) string {
    var b strings.Builder

    for _, r := range line {
        if opts.zeroWidth {
            if zw, ok := formatZeroWidth(r); ok {
                b.WriteString(zw)
                continue
            }
        }

        if opts.tabs && r == '\t' {
            b.WriteString("^I")
            continue
        }

        if opts.space && r == ' ' {
            b.WriteRune('\u00b7')
            continue
        }

        if opts.nonPrinting {
            b.WriteString(formatNonPrintable(r))
            continue
        }

        b.WriteRune(r)
    }

    if opts.end && hasNewline {
        b.WriteByte('$')
    }

    if hasNewline {
        b.WriteByte('\n')
    }

    return b.String()
}

// Copyright (c) 2026 Senzdetta