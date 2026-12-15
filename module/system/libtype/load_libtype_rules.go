// https://github.com/SenzdettaCore/blsys

package libtype

import (
    "strings"
)

func loadLibtypeRules(raw string) []libtypeRule {
    var rules []libtypeRule

    for _, line := range strings.Split(raw, "\n") {
        trimmed := strings.TrimSpace(line)
        if trimmed == "" || strings.HasPrefix(
            trimmed, "#",
        ) || strings.HasPrefix(trimmed, "//") {
            continue
        }

        if idx := strings.Index(trimmed, "//"); idx != -1 {
            trimmed = strings.TrimSpace(trimmed[:idx])
        }

        if idx := strings.IndexByte(trimmed, '#'); idx != -1 {
            trimmed = strings.TrimSpace(trimmed[:idx])
        }

        colonIdx := strings.IndexByte(trimmed, ':')
        if colonIdx <= 0 {
            continue
        }

        pattern := strings.ToLower(
            strings.TrimSpace(trimmed[:colonIdx]),
        )

        lib := strings.ToLower(
            strings.TrimSpace(trimmed[colonIdx+1:]),
        )

        if pattern == "" || lib == "" {
            continue
        }

        rules = append(
            rules, libtypeRule{
                pattern: pattern,
                lib: lib,
            },
        )
    }

    return rules
}

// Copyright (c) 2026 Senzdetta