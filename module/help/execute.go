// https://github.com/SenzdettaCore/blsys

package help

import (
    "fmt"
    "os"
    "github.com/SenzdettaCore/blsys/utils/invinput"
    "github.com/SenzdettaCore/blsys/utils/color"
    "github.com/SenzdettaCore/blsys/module/copy"
    "github.com/SenzdettaCore/blsys/module/move"
    "github.com/SenzdettaCore/blsys/module/remove"
    "github.com/SenzdettaCore/blsys/module/create"
    "github.com/SenzdettaCore/blsys/module/fsclear"
    "github.com/SenzdettaCore/blsys/module/chmod"
    "github.com/SenzdettaCore/blsys/module/symlink"
    "github.com/SenzdettaCore/blsys/module/lookpath"
    "github.com/SenzdettaCore/blsys/module/codegen"
    "github.com/SenzdettaCore/blsys/module/tmpdir"
    "github.com/SenzdettaCore/blsys/module/bindir"
    "github.com/SenzdettaCore/blsys/module/platform"
    "github.com/SenzdettaCore/blsys/module/geteuid"
    "github.com/SenzdettaCore/blsys/module/manifest"
    "github.com/SenzdettaCore/blsys/module/find"
    "github.com/SenzdettaCore/blsys/module/runcmd"
    "github.com/SenzdettaCore/blsys/module/optdir"
    "github.com/SenzdettaCore/blsys/module/install"
    "github.com/SenzdettaCore/blsys/module/fhttp"
    "github.com/SenzdettaCore/blsys/module/cat"
    "github.com/SenzdettaCore/blsys/module/regex"
    "github.com/SenzdettaCore/blsys/module/arch"
    "github.com/SenzdettaCore/blsys/module/editor"
)

func Execute(args []string) {
    var (
        example bool
        showinfo bool
    )

    for i := 0; i < len(args); i++ {
        var valPtr *string

        switch args[i] {
            case "--example":
                example = true
                continue
            case "--showinfo":
                showinfo = true
                continue
            default:
                invinput.InvalidOption(
                    fmt.Sprintf(
                        "--create %s",
                        args[i],
                    ),
                )
                os.Exit(1)
        }

        i++
        *valPtr = args[i]
    }

    version := "v0.1"
    fmt.Printf(
        "%s[ %sBLSYS %s%s %s]%s\n" +
        "%s[ %sSenzdetta Installer Framework & Scripting Utility %s]%s\n" +
        "%s[ %sDeveloped by %s@Senzdetta %s(%sgithub.com/Senzdetta%s) ]%s\n" +
        "%s[ %sPublished at %sgithub.com/SenzdettaCore/blsys %s]%s\n" +
        "%s[ %sLicensed under %sApache 2.0 %s]%s\n",
        color.DG, color.N, color.GG, version, color.DG, color.N,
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

    Msghelp(showinfo, example)
    copy.Msghelp(showinfo, example)
    move.Msghelp(showinfo, example)
    remove.Msghelp(showinfo, example)
    create.Msghelp(showinfo, example)
    fsclear.Msghelp(showinfo, example)
    chmod.Msghelp(showinfo, example)
    symlink.Msghelp(showinfo, example)
    lookpath.Msghelp(showinfo, example)
    codegen.Msghelp(showinfo, example)
    tmpdir.Msghelp(showinfo, example)
    bindir.Msghelp(showinfo, example)
    platform.Msghelp(showinfo, example)
    geteuid.Msghelp(showinfo, example)
    manifest.Msghelp(showinfo, example)
    find.Msghelp(showinfo, example)
    runcmd.Msghelp(showinfo, example)
    optdir.Msghelp(showinfo, example)
    install.Msghelp(showinfo, example)
    fhttp.Msghelp(showinfo, example)
    cat.Msghelp(showinfo, example)
    regex.Msghelp(showinfo, example)
    arch.Msghelp(showinfo, example)
    editor.Msghelp(showinfo, example)

    fmt.Println()
    fmt.Printf(
        "%s[ %sMade with %s❤ %s~love. %s]%s\n",
        color.DG, color.WW, color.R, color.WW, color.DG, color.N,
    )
}

// Copyright (c) 2026 Senzdetta