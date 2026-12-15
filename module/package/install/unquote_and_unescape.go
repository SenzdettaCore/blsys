// https://github.com/SenzdettaCore/blsys

package install

import (
    "strings"
)

func unquoteAndUnescape(s string) string {
    s = strings.TrimSpace(s)
    if len(s) >= 2 {
        if (s[0] == '\'' && s[len(s)-1] == '\'') ||
            (s[0] == '"' && s[len(s)-1] == '"') {
                s = s[1 : len(s)-1]
        }
    }
    return unescapeCommand(s)
}

// Copyright (c) 2026 Senzdetta