// https://github.com/SenzdettaCore/blsys

package libtype

import (
    "strings"
    "os"
)

func isTermuxEnv() bool {
    termuxVer := strings.TrimSpace(
        os.Getenv("TERMUX_VERSION"),
    )

    if termuxVer == "" {
        return false
    }

    ldPreload := strings.ToLower(
        strings.TrimSpace(
            os.Getenv("LD_PRELOAD"),
        ),
    )

    if ldPreload == "" {
        return false
    }

    return matchWildcard(
        "*termux*",
        ldPreload,
    )
}

// Copyright (c) 2026 Senzdetta