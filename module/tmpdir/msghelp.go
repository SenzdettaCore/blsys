// https://github.com/SenzdettaCore/blsys

package tmpdir

import (
    "fmt"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func Msghelp(showinfo, example bool) {
    fmt.Printf(
        "%s* %s--tmpdir%s\n",
        color.DG, color.GG, color.N,
    )

    if showinfo {
        sym := "└──"
        if example {
            sym = "├──"
        }

        fmt.Printf(
            "%s%s %spath to the temporary operating system folder%s\n",
            color.DG, sym, color.WW, color.N,
        )
    }

    if example {
        fmt.Printf(
            "%s└── %sexample:%s\n" +
            "   %s› %s--tmpdir%s\n",
            color.DG, color.WW, color.N,
            color.DG, color.GG, color.N,
        )
    }
}

// Copyright (c) 2026 Senzdetta