// https://github.com/SenzdettaCore/blsys

package help

import (
    "os"
    "strings"
    "strconv"
    "golang.org/x/term"
)

func getTermWidth() int {
    if val := strings.TrimSpace(
        os.Getenv("COLUMNS"),
    ); val != "" {
        if cols, err := strconv.Atoi(
            val,
        ); err == nil && cols > 0 {
            return cols
        }
    }

    fd := int(os.Stdout.Fd())
    if term.IsTerminal(fd) {
        if cols, _, err := term.GetSize(
            fd,
        ); err == nil && cols > 0 {
            return cols
        }
    }

    return 80
}

// Copyright (c) 2026 Senzdetta