// https://github.com/SenzdettaCore/blsys

package termclear

import (
    "fmt"
    "os"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func Execute(args []string) {
    if _, err := fmt.Print(
        "\x1b[2J\x1b[3J\x1b[H",
    ); err != nil {
        fmt.Fprintf(
            os.Stderr,
            "%s[!] %sFailed to clear terminal: %s%v%s\n",
            color.R, color.N, color.GG, err, color.N,
        )
        os.Exit(1)
    }
}

// Copyright (c) 2026 Senzdetta