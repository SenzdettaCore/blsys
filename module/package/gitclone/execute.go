// https://github.com/SenzdettaCore/blsys

package gitclone

import (
    "fmt"
    "os"
    "strings"
    "github.com/SenzdettaCore/blsys/utils"
    "github.com/SenzdettaCore/blsys/utils/invinput"
)

func Execute(args []string) {
    if len(args) == 0 {
        invinput.MissingArgument()
        os.Exit(1)
    }

    var (
        remote string
        execCmd string
        recursive bool
        noSuppressOutput bool
    )

    for i := 0; i < len(args); i++ {
        switch args[i] {
            case "--exec":
                if i+1 >= len(args) {
                    invinput.MissingArgument()
                    os.Exit(1)
                }
                i++
                execCmd = args[i]
            case "--recursive":
                recursive = true
            case "--no-suppress-output":
                noSuppressOutput = true
            default:
                if strings.HasPrefix(args[i], "-") {
                    invinput.InvalidOption(
                        fmt.Sprintf(
                            "--gitclone %s",
                            args[i],
                        ),
                    )
                    os.Exit(1)
                }

                if remote == "" {
                    remote = args[i]
                } else {
                    invinput.InvalidOption(
                        fmt.Sprintf(
                            "--gitclone %s",
                            args[i],
                        ),
                    )
                    os.Exit(1)
                }
        }
    }

    if remote == "" || strings.TrimSpace(execCmd) == "" {
        invinput.MissingArgument()
        os.Exit(1)
    }

    gitPath, err := checkGitBinary()
    if err != nil {
        utils.Error(err)
        os.Exit(1)
    }

    cloneDir := resolveCloneDir(remote)

    if err := os.RemoveAll(cloneDir); err != nil {
        utils.Error(
            fmt.Errorf(
                "failed to clean previous clone dir (%w)",
                err,
            ),
        )
        os.Exit(1)
    }

    if err := os.MkdirAll(cloneDir, 0755); err != nil {
        utils.Error(
            fmt.Errorf(
                "failed to create clone dir (%w)",
                err,
            ),
        )
        os.Exit(1)
    }

    cleanup := newCleanupController(cloneDir)
    cleanup.startSignalTrap(
        func(exitCode int) {
            os.Exit(exitCode)
        },
    )

    defer cleanup.stopSignalTrap()
    defer cleanup.removeTarget()

    exitCode := runner(
        gitPath, remote,
        cloneDir, execCmd,
        recursive, noSuppressOutput,
    )

    cleanup.removeTarget()
    if exitCode != 0 {
        os.Exit(exitCode)
    }
}

// Copyright (c) 2026 Senzdetta