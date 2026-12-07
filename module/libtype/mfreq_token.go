// https://github.com/SenzdettaCore/blsys

package libtype

import (
    "strings"
)

func mfreqToken(input string) string {
    replacer := strings.NewReplacer(
        "/", " ",
        "-", " ",
        "_", " ",
        `"`, " ",
        "'", " ",
        "(", " ",
        ")", " ",
        ":", " ",
        ",", " ",
        "=", " ",
    )

    tokens := strings.Fields(
        strings.ToLower(
            replacer.Replace(input),
        ),
    )

    counts := make(map[string]int)
    order := make([]string, 0)

    for _, tok := range tokens {
        if tok == "" {
            continue
        }

        if _, exists := counts[tok]; !exists {
            order = append(order, tok)
        }

        counts[tok]++
    }

    best := ""
    bestCount := 0

    for _, tok := range order {
        if counts[tok] > bestCount {
            bestCount = counts[tok]
            best = tok
        }
    }

    return best
}

// Copyright (c) 2026 Senzdetta