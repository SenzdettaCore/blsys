// https://github.com/SenzdettaCore/blsys

package install

import (
    "strings"
    "fmt"
)

func unwrapParenDefinition(entry string) (string, error) {
    s := strings.TrimSpace(entry)
    if len(s) < 2 || s[0] != '(' || s[len(s)-1] != ')' {
        return "", fmt.Errorf(
            "each backend definition must be enclosed in (...) (got %s)",
            entry,
        )
    }

    var (
        inSingle bool
        inDouble bool
        escaped bool
        depth int
    )

    for i := 0; i < len(s); i++ {
        ch := s[i]

        if escaped {
            escaped = false
            continue
        }

        if ch == '\\' {
            escaped = true
            continue
        }

        if !inDouble && ch == '\'' {
            inSingle = !inSingle
            continue
        }

        if !inSingle && ch == '"' {
            inDouble = !inDouble
            continue
        }

        if !inSingle && !inDouble {
            if ch == '(' {
                depth++
            } else if ch == ')' {
                depth--
                if depth == 0 && i < len(s)-1 {
                    return "", fmt.Errorf(
                        "unexpected trailing content outside (...) (%s)",
                        entry,
                    )
                }

                if depth < 0 {
                    return "", fmt.Errorf(
                        "unbalanced ')' in backend definition (%s)",
                        entry,
                    )
                }
            }
        }
    }

    if depth != 0 {
        return "", fmt.Errorf(
            "unclosed '(' in backend definition (%s)",
            entry,
        )
    }

    return strings.TrimSpace(
        s[1 : len(s)-1],
    ), nil
}

// Copyright (c) 2026 Senzdetta