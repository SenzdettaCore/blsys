// https://github.com/SenzdettaCore/blsys

package manifest

import (
    "strings"
    "fmt"
)

func formatManifestValue(rawVal string) string {
    normalized := strings.ReplaceAll(
        rawVal,
        "\r\n", "\n",
    )

    normalized = strings.ReplaceAll(
        normalized,
        `\n`, "\n",
    )

    if strings.Contains(normalized, "\n") {
        rawItems := strings.Split(normalized, "\n")
        var items []string

        for _, it := range rawItems {
            item := strings.TrimSpace(it)
            if item != "" {
                items = append(
                    items,
                    fmt.Sprintf(
                        "%q",
                        item,
                    ),
                )
            }
        }

        return "[" + strings.Join(items, ", ") + "]"
    }

    return fmt.Sprintf(
        "%q",
        normalized,
    )
}

// Copyright (c) 2026 Senzdetta