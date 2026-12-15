// https://github.com/SenzdettaCore/blsys

package install

import (
    "fmt"
    "strings"
    "unicode"
)

func splitAliasAndCommand(inner string) (string, string, error) {
    var (
        inSingle bool
        inDouble bool
        escaped  bool
        eqIdx = -1
    )

    for i := 0; i < len(inner); i++ {
        ch := inner[i]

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

        if !inSingle && !inDouble && ch == '=' {
            eqIdx = i
            break
        }
    }

    if eqIdx == -1 {
        return "", "", fmt.Errorf(
            "missing '=' in backend definition (%s)",
            inner,
        )
    }

    rawAlias := strings.TrimSpace(inner[:eqIdx])
    rawCmd := strings.TrimSpace(inner[eqIdx+1:])

    alias := unquoteAndUnescape(rawAlias)
    if alias == "" {
        return "", "", fmt.Errorf(
            "empty backend alias in definition (%s)",
            inner,
        )
    }

    for _, r := range alias {
        if !(unicode.IsLetter(r) ||
            unicode.IsDigit(r) ||
            r == '_' ||
            r == '-') {
                return "", "", fmt.Errorf(
                    "invalid character %q in backend alias %q",
                    r, alias,
                )
        }
    }

    cmd := unescapeCommand(rawCmd)
    if cmd == "" {
        return "", "", fmt.Errorf(
            "empty command for backend alias %q",
            alias,
        )
    }

    return alias, cmd, nil
}

// Copyright (c) 2026 Senzdetta