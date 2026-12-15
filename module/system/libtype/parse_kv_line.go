// https://github.com/SenzdettaCore/blsys

package libtype

import (
    "strings"
)

func parseKVLine(line string) (key, val string, ok bool) {
    trimmed := strings.TrimSpace(line)
    if trimmed == "" || strings.HasPrefix(trimmed, "#") {
        return "", "", false
    }

    eqIdx := strings.IndexByte(trimmed, '=')
    if eqIdx <= 0 {
        return "", "", false
    }

    key = strings.TrimSpace(trimmed[:eqIdx])
    rawVal := strings.TrimSpace(trimmed[eqIdx+1:])

    if len(rawVal) >= 2 {
        first := rawVal[0]
        last := rawVal[len(rawVal)-1]
        if (first == '"' && last == '"') || (first == '\'' && last == '\'') {
            rawVal = rawVal[1 : len(rawVal)-1]
        }
    }

    return key, strings.TrimSpace(rawVal), true
}

// Copyright (c) 2026 Senzdetta