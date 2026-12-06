// https://github.com/SenzdettaCore/blsys

package fhttp

import (
    "fmt"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func Msghelp(showinfo, example bool) {
    fmt.Printf(
        "%s* %s--fhttp %s<url> [--output <file>] [--nopgbar]%s\n",
        color.DG, color.GG, color.CC, color.N,
    )

    if showinfo {
        sym := "└──"
        if example {
            sym = "├──"
        }

        fmt.Printf(
            "%s%s %sfetch a file from the internet%s\n",
            color.DG, sym, color.WW, color.N,
        )
    }

    if example {
        fmt.Printf(
            "%s└── %sexample:%s\n" +
            "   %s› %s--fhttp %s'https://domain.com/direct/file.txt'%s\n" +
            "   %s› %s--fhttp %s'https://github.com/SenzdettaCore/blsys/releases/download/latest/blsys-linux-x86_64' --output blsys --nopgbar%s\n",
            color.DG, color.WW, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
        )
    }
}

// Copyright (c) 2026 Senzdetta