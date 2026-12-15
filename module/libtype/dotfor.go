// https://github.com/SenzdettaCore/blsys

package libtype

import (
    "os"
    "strings"
)

func dotfor(path string) string {
    data, err := os.ReadFile(path)
    if err != nil {
        return detectNativeOSType()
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
                        id = strings.ToLower(
                            strings.TrimSpace(v),
                        )
                    }
            }

            cleanFullLines = append(
                cleanFullLines,
                k+"="+v,
            )
        } else {
            cleanFullLines = append(
                cleanFullLines,
                trimmed,
            )
        }
    }

    if id != "" {
        if id == "android" {
            return resolveAndroidTermux("android")
        }
        return id
    }

    rules := loadLibtypeRules(libType)
    merged := strings.TrimSpace(
        prettyName + " " + name,
    )

    var topToken string
    if merged != "" {
        topToken = mfreqToken(merged)
    } else {
        topToken = mfreqToken(
            strings.Join(
                cleanFullLines,
                "\n",
            ),
        )
    }

    for _, cand := range []string{topToken, merged} {
        target := strings.ToLower(
            strings.TrimSpace(cand),
        )

        if target == "" {
            continue
        }

        for _, rule := range rules {
            if matchWildcard(rule.pattern, target) {
                if rule.pattern == "android" {
                    return resolveAndroidTermux("android")
                }
                return rule.pattern
            }
        }
    }

    if topToken != "" && topToken != "linux" {
        if topToken == "android" {
            return resolveAndroidTermux("android")
        }
        return topToken
    }

    return detectNativeOSType()
}

// Copyright (c) 2026 Senzdetta