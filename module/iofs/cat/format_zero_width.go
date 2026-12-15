// https://github.com/SenzdettaCore/blsys

package cat

import (
    "fmt"
)

func formatZeroWidth(r rune) (string, bool) {
    switch r {
        case '\u200b':
            return "<ZWSP>", true
        case '\u200c':
            return "<ZWNJ>", true
        case '\u200d':
            return "<ZWJ>", true
        case '\ufeff':
            return "<BOM>", true
        case '\u2060':
            return "<WJ>", true
        case '\u180e':
            return "<MVS>", true
        case '\u200e',
            '\u200f',
            '\u202a',
            '\u202b',
            '\u202c',
            '\u202d',
            '\u202e',
            '\u2061',
            '\u2062',
            '\u2063',
            '\u2064',
            '\u2066',
            '\u2067',
            '\u2068',
            '\u2069':
                return fmt.Sprintf(
                    "<ZW:U+%04X>",
                    r,
                ), true
        default:
            return "", false
    }
}

// Copyright (c) 2026 Senzdetta