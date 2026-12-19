// https://github.com/SenzdettaCore/blsys

package getconf

import (
    "errors"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "sync"
    "github.com/SenzdettaCore/blsys/utils"
    "github.com/SenzdettaCore/blsys/utils/invinput"
)

func Execute(args []string) {
    if len(args) == 0 {
        invinput.MissingArgument()
        os.Exit(1)
    }

    binPath, cleanupDir, err := extractGetconf()
    if err != nil {
        utils.Error(err)
        os.Exit(1)
    }

    var once sync.Once
    cleanup := func() {
        once.Do(
            func() {
                _ = os.RemoveAll(cleanupDir)
                blsysDir := filepath.Join(
                    os.TempDir(), "blsys",
                )

                if _, statErr := os.Stat(
                    blsysDir,
                ); statErr == nil {
                    _ = os.RemoveAll(blsysDir)
                }
            },
        )
    }
    defer cleanup()

    cmd := exec.Command(binPath, args...)
    cmd.Stdin = os.Stdin
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr

    if err := cmd.Run(); err != nil {
        cleanup()
        var exitErr *exec.ExitError
        if errors.As(err, &exitErr) {
            os.Exit(exitErr.ExitCode())
        }

        utils.Error(
            fmt.Errorf(
                "failed to run getconf (%w)",
                err,
            ),
        )
        os.Exit(1)
    }
}

// Copyright (c) 2026 Senzdetta