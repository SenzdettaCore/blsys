// https://github.com/SenzdettaCore/blsys

package install

import (
    "strings"
)

func resolveBackendLabel(
    backendAlias, currentBackend string,
) string {
    if backendAlias != "" {
        if _, exists := BackendRegistry[backendAlias]; exists {
            return backendAlias
        }
        return backendAlias
    }

    trimmed := strings.TrimSpace(currentBackend)
    if trimmed == "" {
        return dsbn()
    }

    fields := strings.Fields(trimmed)
    if len(fields) > 0 {
        return fields[0]
    }

    return "custom"
}

// Copyright (c) 2026 Senzdetta