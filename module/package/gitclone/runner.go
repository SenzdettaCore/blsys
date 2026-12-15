// https://github.com/SenzdettaCore/blsys

package gitclone

import (
    "strings"
    "bytes"
    "fmt"
    "io"
    "os"
    "os/exec"
    "github.com/SenzdettaCore/blsys/utils"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func runner(
    gitPath, remote, cloneDir, execCmd string,
    recursive, noSuppressOutput bool,
) int {
    fmt.Printf(
        "%s[*] %sCloning repository: %s%s %s-> %s%s%s",
        color.B, color.N, color.GG, remote,
        color.DG, color.GG, cloneDir, color.N,
    )

    if noSuppressOutput {
        fmt.Println()
    }

    gitArgs := []string{
        "clone",
        "--depth", "1",
    }

    if recursive {
        gitArgs = append(gitArgs, "--recursive")
    }

    gitArgs = append(
        gitArgs,
        normalizeRemote(remote),
        cloneDir,
    )

    var gitStderr bytes.Buffer
    cloneCmd := exec.Command(gitPath, gitArgs...)
    cloneCmd.Stdin = os.Stdin

    if noSuppressOutput {
        cloneCmd.Stdout = os.Stdout
        cloneCmd.Stderr = os.Stderr
    } else {
        cloneCmd.Stdout = io.Discard
        cloneCmd.Stderr = &gitStderr
    }

    if err := cloneCmd.Run(); err != nil {
        if noSuppressOutput {
            fmt.Printf(
                "%s[!] %sClone status: %s%s %s- %serror: %s1%s\n",
                color.R, color.N, color.GG, remote,
                color.DG, color.N, color.R, color.N,
            )
        } else {
            fmt.Printf(
                " %s- %serror: %s1%s\n",
                color.DG, color.N, color.R, color.N,
            )

            errDetail := strings.TrimSpace(gitStderr.String())
            if errDetail != "" {
                fmt.Fprintf(
                    os.Stderr,
                    "%s[!] %sFailed to clone repository: %s%s%s\n",
                    color.R, color.N, color.GG, remote, color.N,
                )

                fmt.Fprintf(
                    os.Stderr,
                    "%s%s%s\n",
                    color.N, errDetail, color.N,
                )
            } else {
                fmt.Fprintf(
                    os.Stderr,
                    "%s[!] %sFailed to clone repository: %s%s %s(%s%v%s)%s\n",
                    color.R, color.N, color.GG, remote,
                    color.DG, color.CC, err, color.DG, color.N,
                )
            }
        }

        return 1
    }

    if noSuppressOutput {
        fmt.Printf(
            "%s[*] %sClone status: %s%s %s- %sexit: %s0%s\n",
            color.B, color.N, color.GG, remote,
            color.DG, color.N, color.GG, color.N,
        )
    } else {
        fmt.Printf(
            " %s- %sexit: %s0%s\n",
            color.DG, color.N, color.GG, color.N,
        )
    }

    fmt.Printf(
        "%s[*] %sExecuting command in %s%s%s: %s%s%s",
        color.B, color.N, color.GG, cloneDir, color.N,
        color.GG, execCmd, color.N,
    )

    if noSuppressOutput {
        fmt.Println()
    }

    bashPath, err := checkBashBinary()
    if err != nil {
        utils.Error(err)
        return 1
    }

    var runStderr bytes.Buffer
    shCmd := exec.Command(bashPath, "-c", execCmd)
    shCmd.Dir = cloneDir
    shCmd.Stdin = os.Stdin

    if noSuppressOutput {
        shCmd.Stdout = os.Stdout
        shCmd.Stderr = os.Stderr
    } else {
        shCmd.Stdout = io.Discard
        shCmd.Stderr = &runStderr
    }

    if err := shCmd.Run(); err != nil {
        if noSuppressOutput {
            fmt.Printf(
                "%s[!] %sCommand status: %s%s %s- %serror: %s1%s\n",
                color.R, color.N, color.GG, execCmd,
                color.DG, color.N, color.R, color.N,
            )
        } else {
            fmt.Printf(
                " %s- %serror: %s1%s\n",
                color.DG, color.N, color.R, color.N,
            )

            errDetail := strings.TrimSpace(runStderr.String())
            if errDetail != "" {
                fmt.Fprintf(
                    os.Stderr,
                    "%s[!] %sCommand failed: %s%s%s\n",
                    color.R, color.N, color.GG, execCmd, color.N,
                )

                fmt.Fprintf(
                    os.Stderr,
                    "%s%s%s\n",
                    color.N, errDetail, color.N,
                )
            } else {
                fmt.Fprintf(
                    os.Stderr,
                    "%s[!] %sCommand failed: %s%s %s(%s%v%s)%s\n",
                    color.R, color.N, color.GG, execCmd,
                    color.DG, color.CC, err, color.DG, color.N,
                )
            }
        }

        return 1
    }

    if noSuppressOutput {
        fmt.Printf(
            "%s[*] %sCommand status: %s%s %s- %sexit: %s0%s\n",
            color.B, color.N, color.GG, execCmd,
            color.DG, color.N, color.GG, color.N,
        )
    } else {
        fmt.Printf(
            " %s- %sexit: %s0%s\n",
            color.DG, color.N, color.GG, color.N,
        )
    }

    return 0
}

// Copyright (c) 2026 Senzdetta