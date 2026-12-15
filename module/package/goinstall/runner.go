// https://github.com/SenzdettaCore/blsys

package goinstall

import (
    "bytes"
    "fmt"
    "io"
    "os"
    "os/exec"
    "strings"

    "github.com/SenzdettaCore/blsys/utils"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func runner(remote, osBinPath string, cmdArgs []string) {
    goPath, err := checkGoBinary()
    if err != nil {
        utils.Error(err)
        os.Exit(1)
    }

    fmt.Printf(
        "%s[*] %sInstalling go package: %s%s %s-> %s%s%s",
        color.B, color.N, color.GG, remote,
        color.DG, color.GG, osBinPath, color.N,
    )

    var stderrBuf bytes.Buffer

    cmd := exec.Command(goPath, cmdArgs...)
    cmd.Env = append(
        os.Environ(),
        fmt.Sprintf(
            "GOBIN=%s",
            osBinPath,
        ),
    )
    cmd.Stdout = io.Discard
    cmd.Stderr = &stderrBuf
    cmd.Stdin = os.Stdin

    if err := cmd.Run(); err != nil {
        fmt.Printf(
            " %s- %serror: %s1%s\n",
            color.DG, color.N, color.R, color.N,
        )

        errDetail := strings.TrimSpace(stderrBuf.String())
        if errDetail != "" {
            fmt.Fprintf(
                os.Stderr,
                "%s[!] %sFailed to install: %s%s%s\n",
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
                "%s[!] %sFailed to install go package: %s%s %s(%s%v%s)%s\n",
                color.R, color.N, color.GG, remote,
                color.DG, color.CC, err, color.DG, color.N,
            )
        }

        os.Exit(1)
    }

    if err := ensureExecutable(remote, osBinPath); err != nil {
        fmt.Printf(
            " %s- %serror: %s1%s\n",
            color.DG, color.N, color.R, color.N,
        )

        fmt.Fprintf(
            os.Stderr,
            "%s[!] %sError: %s%v%s\n",
            color.R, color.N, color.GG, err, color.N,
        )

        os.Exit(1)
    }

    fmt.Printf(
        " %s- %sexit: %s0%s\n",
        color.DG, color.N, color.GG, color.N,
    )
}

// Copyright (c) 2026 Senzdetta