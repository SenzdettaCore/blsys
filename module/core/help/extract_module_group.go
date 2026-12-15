// https://github.com/SenzdettaCore/blsys

package help

import (
    "strings"
)

func extractModuleGroup(modName string) string {
    trimmed := strings.TrimSpace(modName)
    if trimmed == "" {
        return "core"
    }

    if idx := strings.IndexByte(trimmed, '/'); idx != -1 {
        prefix := strings.TrimSpace(trimmed[:idx])
        if prefix != "" {
            return prefix
        }
    }

    return "core"
}

// Copyright (c) 2026 Senzdetta