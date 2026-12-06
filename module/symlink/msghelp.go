// https://github.com/SenzdettaCore/blsys

package symlink

import (
    "fmt"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func Msghelp(showinfo, example bool) {
    fmt.Printf(
        "%s* %s--symlink %s--source <src> --dest <dest> [--mode <perm>] [--force]%s\n",
        color.DG, color.GG, color.CC, color.N,
    )

    if showinfo {
        sym := "└──"
        if example {
            sym = "├──"
        }

        fmt.Printf(
            "%s%s %screate a symlink with permissions%s\n",
            color.DG, sym, color.WW, color.N,
        )
    }

    if example {
        fmt.Printf(
            "%s└── %sexample:%s\n" +
            "   %s› %s--symlink %s--source file.txt --dest file2.txt%s\n" +
            "   %s› %s--symlink %s--source mydir --dest mydir2 --mode 0755%s\n" +
            "   %s› %s--symlink %s--source mytool --dest /usr/bin/mytool --mode 0755 --force%s\n",
            color.DG, color.WW, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
        )
    }
}

// Copyright (c) 2026 Senzdetta