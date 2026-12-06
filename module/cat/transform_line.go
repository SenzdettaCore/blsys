// https://github.com/SenzdettaCore/blsys

package cat

import (
    "strings"
)

func transformLine(
    line string,
    hasNewline bool,
    showMode string,
) string {
    var b strings.Builder

    switch showMode {
        case "all":
            for _, r := range line {
                if zw, ok := formatZeroWidth(r); ok {
                    b.WriteString(zw)
                } else if r == '\t' {
                    b.WriteString("^I")
                } else if r == ' ' {
                    b.WriteRune('\u00b7')
                } else {
                    b.WriteString(formatNonPrintable(r))
                }
            }

            if hasNewline {
                b.WriteByte('$')
            }
        case "nonprinting":
            for _, r := range line {
                if zw, ok := formatZeroWidth(r); ok {
                    b.WriteString(zw)
                } else {
                    b.WriteString(formatNonPrintable(r))
                }
            }
        case "zerowidth":
            for _, r := range line {
                if zw, ok := formatZeroWidth(r); ok {
                    b.WriteString(zw)
                } else {
                    b.WriteRune(r)
                }
            }
        case "tabs":
            for _, r := range line {
                if r == '\t' {
                    b.WriteString("^I")
                } else {
                    b.WriteRune(r)
                }
            }
        case "space":
            for _, r := range line {
                if r == ' ' {
                    b.WriteRune('\u00b7')
                } else {
                    b.WriteRune(r)
                }
            }
        case "end":
            b.WriteString(line)
            if hasNewline {
                b.WriteByte('$')
            }
        default:
            b.WriteString(line)
    }

    if hasNewline {
        b.WriteByte('\n')
    }

    return b.String()
}

// Copyright (c) 2026 Senzdetta