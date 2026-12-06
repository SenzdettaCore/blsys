// https://github.com/SenzdettaCore/blsys

package codegen

import (
    "fmt"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func Msghelp(showinfo, example bool) {
    fmt.Printf(
        "%s* %s--codegen %s<[<typemod>:]module|--list> [--noext]%s\n",
        color.DG, color.GG, color.CC, color.N,
    )

    if showinfo {
        sym := "└──"
        if example {
            sym = "├──"
        }

        fmt.Printf(
            "%s%s %sgenerate bash code, from embedded/binary, local/disk, or the internet%s\n",
            color.DG, sym, color.WW, color.N,
        )
    }

    if example {
        fmt.Printf(
            "%s└── %sexample:%s\n" +
            "   %s› %s--codegen %s--list%s\n" +
            "   %s› %s--codegen %siofs/chmod%s\n" +
            "   %s› %s--codegen %simod:path/pathvar%s\n" +
            "   %s› %s--codegen %sxmod:/absolute/to/mymod%s\n" +
            "   %s› %s--codegen %snetmod:domain.com/direct/mod.sh --noext%s\n",
            color.DG, color.WW, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
        )
    }
}

// Copyright (c) 2026 Senzdetta