// https://github.com/SenzdettaCore/blsys

package install

import (
    "strings"
)

func stripShebangAndRuntime(content string) string {
    normalized := strings.ReplaceAll(content, "\r\n", "\n")
    lines := strings.Split(normalized, "\n")

    startIdx := 0
    if len(lines) > 0 && strings.HasPrefix(lines[0], "#!") {
        startIdx = 1
    }

    var out []string
    inBlock := false
    inLegacyFunc := false

    for i := startIdx; i < len(lines); i++ {
        line := lines[i]
        trimmed := strings.TrimSpace(line)

        if !inBlock && trimmed == installRuntimeStart {
            inBlock = true
            continue
        }

        if inBlock {
            if trimmed == installRuntimeEnd {
                inBlock = false
            }
            continue
        }

        if !inLegacyFunc && strings.HasPrefix(
            trimmed,
            "function blsys::install()",
        ) {
            if len(out) > 0 && strings.Contains(
                out[len(out)-1],
                "declare -F blsys::install",
            ) {
                out = out[:len(out)-1]
            }

            inLegacyFunc = true
            continue
        }

        if inLegacyFunc {
            if strings.Contains(
                line,
                "readonly -f blsys::install",
            ) {
                inLegacyFunc = false
            }
            continue
        }

        out = append(out, line)
    }

    body := strings.Join(out, "\n")
    body = strings.TrimLeft(body, "\n")

    return body
}

// Copyright (c) 2026 Senzdetta