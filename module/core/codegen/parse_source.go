// https://github.com/SenzdettaCore/blsys

package codegen

import (
    "strings"
)

func parseSource(raw string) (sourceType, sourceTarget string) {
    prefix, rest, hasColon := strings.Cut(raw, ":")
    if !hasColon {
        return "imod", raw
    }

    switch prefix {
        case "imod", "xmod", "netmod":
            return prefix, rest
        default:
            return "imod", raw
    }
}

// Copyright (c) 2026 Senzdetta