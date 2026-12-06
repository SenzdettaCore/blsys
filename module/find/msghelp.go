// https://github.com/SenzdettaCore/blsys

package find

import (
    "fmt"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func Msghelp(showinfo, example bool) {
    fmt.Printf(
        "%s* %s--find %s<path> [--type <all|file|dir|symlink>] [--contains <pattern>|--regex <pattern>] [--maxdepth <num>] [--basename]%s\n",
        color.DG, color.GG, color.CC, color.N,
    )

    if showinfo {
        sym := "└──"
        if example {
            sym = "├──"
        }

        fmt.Printf(
            "%s%s %sfind files/directories/symlinks or all of them with pattern support%s\n",
            color.DG, sym, color.WW, color.N,
        )
    }

    if example {
        ex := "./src --type file --regex '^handler_.*\\.go$'"

        fmt.Printf(
            "%s└── %sexample:%s\n" +
            "   %s› %s--find %s.%s\n" +
            "   %s› %s--find %s$HOME/ --type file --contains '*.py' --maxdepth 2%s\n" +
            "   %s› %s--find %sto/path --type symlink --basename%s\n" +
            "   %s› %s--find %s%s%s\n",
            color.DG, color.WW, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, ex, color.N,
        )
    }
}

// Copyright (c) 2026 Senzdetta