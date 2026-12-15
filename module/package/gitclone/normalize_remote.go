// https://github.com/SenzdettaCore/blsys

package gitclone

import (
    "strings"
)

func normalizeRemote(remote string) string {
    trimmed := strings.TrimSpace(remote)

    if strings.Contains(trimmed, "://") ||
        strings.HasPrefix(trimmed, "git@") ||
        strings.HasPrefix(trimmed, "/") ||
        strings.HasPrefix(trimmed, "./") ||
        strings.HasPrefix(trimmed, "../") {
            return trimmed
    }

    return "https://" + trimmed
}

// Copyright (c) 2026 Senzdetta