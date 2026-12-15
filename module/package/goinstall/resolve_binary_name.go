// https://github.com/SenzdettaCore/blsys

package goinstall

import (
    "path"
    "strings"
)

func resolveBinaryName(remote string) string {
    clean := remote
    if idx := strings.Index(clean, "@"); idx != -1 {
        clean = clean[:idx]
    }

    return path.Base(clean)
}

// Copyright (c) 2026 Senzdetta