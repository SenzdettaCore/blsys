// https://github.com/SenzdettaCore/blsys

package cat

import (
    "strings"
    "fmt"
)

func parseShowOptions(raw string) (showOptions, error) {
    var opts showOptions
    if strings.TrimSpace(raw) == "" {
        return opts, nil
    }

    parts := strings.Split(raw, ",")
    for _, part := range parts {
        mode := strings.ToLower(strings.TrimSpace(part))
        if mode == "" {
            continue
        }

        switch mode {
            case "all":
                opts.zeroWidth = true
                opts.tabs = true
                opts.space = true
                opts.nonPrinting = true
                opts.end = true
            case "nonprinting":
                opts.nonPrinting = true
            case "zerowidth":
                opts.zeroWidth = true
            case "tabs":
                opts.tabs = true
            case "space":
                opts.space = true
            case "end":
                opts.end = true
            default:
                return showOptions{}, fmt.Errorf(
                    "invalid show mode: --show %q",
                    mode,
                )
        }
    }

    return opts, nil
}

// Copyright (c) 2026 Senzdetta