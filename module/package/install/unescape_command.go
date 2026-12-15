// https://github.com/SenzdettaCore/blsys

package install

import (
    "strings"
)

func unescapeCommand(s string) string {
    var (
        out strings.Builder
        escaped bool
    )

    for i := 0; i < len(s); i++ {
        ch := s[i]
        if escaped {
            switch ch {
                case '\\':
                    out.WriteByte('\\')
                case '"':
                    out.WriteByte('"')
                case '\'':
                    out.WriteByte('\'')
                case '(':
                    out.WriteByte('(')
                case ')':
                    out.WriteByte(')')
                case 'n':
                    out.WriteByte('\n')
                case 't':
                    out.WriteByte('\t')
                default:
                    out.WriteByte('\\')
                    out.WriteByte(ch)
            }
            escaped = false
            continue
        }

        if ch == '\\' {
            escaped = true
            continue
        }

        out.WriteByte(ch)
    }

    if escaped {
        out.WriteByte('\\')
    }

    return strings.TrimSpace(out.String())
}

// Copyright (c) 2026 Senzdetta