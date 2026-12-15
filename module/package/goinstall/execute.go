// https://github.com/SenzdettaCore/blsys

package goinstall

import (
    "fmt"
    "os"
    "strings"
    "path/filepath"
    "github.com/SenzdettaCore/blsys/utils/invinput"
)

func Execute(args []string) {
    if len(args) == 0 {
        invinput.MissingArgument()
        os.Exit(1)
    }

    var (
        remote string
        extraArgs []string
    )

    for _, arg := range args {
        if remote == "" {
            if strings.HasPrefix(arg, "-") {
                invinput.InvalidOption(
                    fmt.Sprintf(
                        "--goinstall %s",
                        arg,
                    ),
                )
                os.Exit(1)
            }
            remote = arg
            continue
        }
        extraArgs = append(extraArgs, arg)
    }

    if remote == "" {
        invinput.MissingArgument()
        os.Exit(1)
    }

    prefix := os.Getenv("PREFIX")
    if prefix == "" {
        prefix = "/usr"
    }

    osBinPath := filepath.Join(prefix, "bin")

    cmdArgs := []string{"install"}
    cmdArgs = append(cmdArgs, extraArgs...)
    cmdArgs = append(cmdArgs, remote)

    runner(remote, osBinPath, cmdArgs)
}

// Copyright (c) 2026 Senzdetta