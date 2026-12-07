// https://github.com/SenzdettaCore/blsys

package libtype

import (
    "os"
    "strings"
)

func dWithOSRel(path string) string {
    data, err := os.ReadFile(path)
    if err != nil {
        return detectNative()
    }

    var prettyName, name, id string
    var cleanFullLines []string

    for _, rawLine := range strings.Split(
        string(data), "\n",
    ) {
        trimmed := strings.TrimSpace(rawLine)
        if trimmed == "" || strings.HasPrefix(
            trimmed, "#",
        ) {
            continue
        }

        if k, v, ok := parseKVLine(trimmed); ok {
            switch k {
                case "PRETTY_NAME":
                    if v != "" {
                        prettyName = v
                    }
                case "NAME":
                    if v != "" {
                        name = v
                    }
                case "ID":
                    if v != "" {
                        id = v
                    }
            }

            cleanFullLines = append(
                cleanFullLines, k+"="+v,
            )
        } else {
            cleanFullLines = append(
                cleanFullLines, trimmed,
            )
        }
    }

    merged := strings.TrimSpace(
        prettyName + " " + name,
    )

    var topToken string

    if merged != "" {
        topToken = mfreqToken(merged)
    } else {
        topToken = mfreqToken(
            strings.Join(
                cleanFullLines, "\n",
            ),
        )
    }

    if matched := matchLibtypeRulesWL(
        topToken, id, merged,
    ); matched != "" {
        return matched
    }

    return detectNative()
}

// Copyright (c) 2026 Senzdetta