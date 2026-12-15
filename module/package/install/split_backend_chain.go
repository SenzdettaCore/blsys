// https://github.com/SenzdettaCore/blsys

package install

import (
    "fmt"
    "strings"
)

func splitBackendChain(input string) ([]string, error) {
    var (
        parts []string
        buf strings.Builder
        inSingle bool
        inDouble bool
        escaped bool
        depth int
    )

    for i := 0; i < len(input); i++ {
        ch := input[i]

        if escaped {
            buf.WriteByte(ch)
            escaped = false
            continue
        }

        if ch == '\\' {
            buf.WriteByte(ch)
            escaped = true
            continue
        }

        if !inDouble && ch == '\'' {
            inSingle = !inSingle
            buf.WriteByte(ch)
            continue
        }

        if !inSingle && ch == '"' {
            inDouble = !inDouble
            buf.WriteByte(ch)
            continue
        }

        if !inSingle && !inDouble {
            if ch == '(' {
                depth++
            } else if ch == ')' {
                depth--
                if depth < 0 {
                    return nil, fmt.Errorf(
                        "unexpected ')' in backend definition (%s)",
                        input,
                    )
                }
            } else if (depth == 0 &&
                ch == ':' &&
                i+1 < len(input) &&
                input[i+1] == ':') {
                    parts = append(parts, buf.String())
                    buf.Reset()
                    i++
                    continue
            }
        }

        buf.WriteByte(ch)
    }

    if escaped {
        return nil, fmt.Errorf(
            "trailing escape character in backend specification",
        )
    }

    if inSingle || inDouble {
        return nil, fmt.Errorf(
            "unclosed quote in backend specification",
        )
    }

    if depth != 0 {
        return nil, fmt.Errorf(
            "unbalanced parentheses in backend specification",
        )
    }

    parts = append(parts, buf.String())
    return parts, nil
}

// Copyright (c) 2026 Senzdetta