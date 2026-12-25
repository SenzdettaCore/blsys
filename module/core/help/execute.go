// https://github.com/SenzdettaCore/blsys

package help

import (
    "os"
    "fmt"
    "github.com/SenzdettaCore/blsys/utils/color"
    "github.com/SenzdettaCore/blsys/utils/invinput"
)

func Execute(args []string) {
    var (
        example bool
        showinfo bool
        moduleFilter string
    )

    for i := 0; i < len(args); i++ {
        switch args[i] {
            case "--example":
                example = true
            case "--showinfo":
                showinfo = true
            case "--module":
                if i+1 >= len(args) {
                    invinput.MissingArgument()
                    os.Exit(1)
                }
                i++
                moduleFilter = args[i]
            default:
                invinput.InvalidOption(
                    fmt.Sprintf(
                        "--help %s",
                        args[i],
                    ),
                )
                os.Exit(1)
        }
    }

    const __version__ = "v0.20261226.0057"

    fmt.Printf(
        "%s[ %sBLSYS %s%s %s]%s\n" +
        "%s[ %sSenzdetta Installer Framework & Scripting Utility %s]%s\n" +
        "%s[ %sDeveloped by %s@Senzdetta %s(%sgithub.com/Senzdetta%s) ]%s\n" +
        "%s[ %sPublished at %sgithub.com/SenzdettaCore/blsys %s]%s\n" +
        "%s[ %sLicensed under %sGPL-3.0 %s]%s\n",
        color.DG, color.N, color.GG, __version__, color.DG, color.N,
        color.DG, color.N, color.DG, color.N,
        color.DG, color.N, color.GG, color.DG, color.GG, color.DG, color.N,
        color.DG, color.N, color.GG, color.DG, color.N,
        color.DG, color.N, color.GG, color.DG, color.N,
    )

    fmt.Println()
    fmt.Printf(
        "Usage: %sblsys %s<option> [<args>]%s\n",
        color.GG, color.CC, color.N,
    )
    fmt.Println()

    renderModhelp(showinfo, example, moduleFilter)

    fmt.Printf(
        "%s[ %sMade with %s❤ %s~love. %s]%s\n",
        color.DG, color.WW, color.R, color.WW, color.DG, color.N,
    )
}

// Copyright (c) 2026 Senzdetta