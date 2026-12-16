// https://github.com/SenzdettaCore/blsys

package shebang

import (
    "fmt"
    "os"
    "strconv"
    "strings"
    "github.com/SenzdettaCore/blsys/utils"
    "github.com/SenzdettaCore/blsys/utils/color"
    "github.com/SenzdettaCore/blsys/utils/invinput"
)

func Execute(args []string) {
    if len(args) == 0 {
        invinput.MissingArgument()
        os.Exit(1)
    }

    opts := shebangOptions{
        maxDepth: -1,
    }

    for i := 0; i < len(args); i++ {
        switch args[i] {
            case "--type":
                if i+1 >= len(args) {
                    invinput.MissingArgument()
                    os.Exit(1)
                }

                i++

                opts.targetType = strings.ToLower(
                    strings.TrimSpace(args[i]),
                )
            case "--maxdepth":
                if i+1 >= len(args) {
                    invinput.MissingArgument()
                    os.Exit(1)
                }

                i++

                md, err := strconv.Atoi(
                    strings.TrimSpace(args[i]),
                )

                if err != nil || md < 0 {
                    fmt.Fprintf(
                        os.Stderr,
                        "%s[!] %sInvalid --maxdepth value: %s%s%s\n",
                        color.R, color.N, color.GG, args[i], color.N,
                    )
                    os.Exit(1)
                }

                opts.maxDepth = md
                opts.hasMaxDepth = true
            case "--target":
                if i+1 >= len(args) {
                    invinput.MissingArgument()
                    os.Exit(1)
                }

                i++

                opts.targetPath = strings.TrimSpace(args[i])
            case "--line":
                if i+1 >= len(args) {
                    invinput.MissingArgument()
                    os.Exit(1)
                }

                i++

                lr, err := parseLineRange(args[i])
                if err != nil {
                    fmt.Fprintf(
                        os.Stderr,
                        "%s[!] %sInvalid --line range: %s%v%s\n",
                        color.R, color.N, color.GG, err, color.N,
                    )
                    os.Exit(1)
                }

                opts.lines = lr
            case "--set":
                if i+1 >= len(args) {
                    invinput.MissingArgument()
                    os.Exit(1)
                }

                i++

                opts.setInterp = strings.TrimSpace(args[i])
            case "--env":
                opts.useEnv = true
            case "--remove":
                opts.remove = true
            default:
                invinput.InvalidOption(
                    fmt.Sprintf(
                        "--shebang %s",
                        args[i]),
                    )
                os.Exit(1)
        }
    }

    if opts.targetType == "" || opts.targetPath == "" {
        invinput.MissingArgument()
        os.Exit(1)
    }

    if opts.targetType != "file" && opts.targetType != "folder" {
        invinput.InvalidOption(
            fmt.Sprintf(
                "--type %s",
                opts.targetType,
            ),
        )
        os.Exit(1)
    }

    if opts.hasMaxDepth && opts.targetType != "folder" {
        fmt.Fprintf(
            os.Stderr,
            "%s[!] %sError: %s--maxdepth %scan only be used with %s--type folder%s\n",
            color.R, color.N, color.GG, color.N, color.GG, color.N,
        )
        os.Exit(1)
    }

    if opts.setInterp != "" && opts.remove {
        fmt.Fprintf(
            os.Stderr,
            "%s[!] %sCannot combine %s--set %sand %s--remove%s\n",
            color.R, color.N, color.GG, color.N, color.GG, color.N,
        )
        os.Exit(1)
    }

    if opts.useEnv && opts.setInterp == "" {
        invinput.MissingArgument()
        os.Exit(1)
    }

    var newShebang string
    if opts.setInterp != "" {
        built, err := buildShebangLine(
            opts.setInterp, opts.useEnv,
        )

        if err != nil {
            utils.Error(err)
            os.Exit(1)
        }

        newShebang = built
    }

    var err error
    if opts.targetType == "file" {
        err = processShebangFile(
            opts.targetPath, opts, newShebang,
        )
    } else {
        err = processShebangFolder(
            opts.targetPath, opts, newShebang,
        )
    }

    if err != nil {
        utils.Error(err)
        os.Exit(1)
    }
}


// Copyright (c) 2026 Senzdetta