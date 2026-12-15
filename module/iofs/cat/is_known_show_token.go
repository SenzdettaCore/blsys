// https://github.com/SenzdettaCore/blsys

package cat

import (
    "strings"
)

func isKnownShowToken(token string) bool {
    cleaned := strings.TrimSpace(
        strings.Trim(token, ","),
    )

    switch cleaned {
        case "all",
            "nonprinting",
            "zerowidth",
            "tabs",
            "space",
            "end":
                return true
        default:
            return false
    }
}

// Copyright (c) 2026 Senzdetta