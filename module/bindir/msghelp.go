// https://github.com/SenzdettaCore/blsys

package bindir

import (
    "fmt"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func Msghelp(showinfo, example bool) {
    fmt.Printf(
        "%s* %s--bindir%s\n",
        color.DG, color.GG, color.N,
    )

    if showinfo {
        sym := "└──"
        if example {
            sym = "├──"
        }

        fmt.Printf(
            "%s%s %spath to the operating system binary folder%s\n",
            color.DG, sym, color.WW, color.N,
        )
    }

    if example {
        fmt.Printf(
            "%s└── %sexample:%s\n" +
            "   %s› %s--bindir%s\n",
            color.DG, color.WW, color.N,
            color.DG, color.GG, color.N,
        )
    }
}

// Copyright (c) 2026 Senzdetta