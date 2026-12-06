// https://github.com/SenzdettaCore/blsys

package install

import (
    "fmt"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func Msghelp(showinfo, example bool) {
    fmt.Printf(
        "%s* %s--install %s--mode <direct|file> --packages <input> [--backend <cmd>]%s\n",
        color.DG, color.GG, color.CC, color.N,
    )

    if showinfo {
        sym := "└──"
        if example {
            sym = "├──"
        }

        fmt.Printf(
            "%s%s %sinstall system packages using fallback syntax%s\n",
            color.DG, sym, color.WW, color.N,
        )
    }

    if example {
        fmt.Printf(
            "%s└── %sexample:%s\n" +
            "   %s› %s--install %s--mode file --packages packages.txt%s\n" +
            "   %s› %s--install %s--mode direct --packages 'python3'%s\n" +
            "   %s› %s--install %s--mode direct --packages 'python3::python::-'%s\n" +
            "   %s› %s--install %s--mode direct --packages 'python3-requests::python-requests::@pip(requests)' --backend 'pip = pip install --upgrade {}'%s\n",
            color.DG, color.WW, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
            color.DG, color.GG, color.CC, color.N,
        )
    }
}

// Copyright (c) 2026 Senzdetta