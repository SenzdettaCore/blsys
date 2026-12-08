// https://github.com/SenzdettaCore/blsys

package editor

import (
    "errors"
    "fmt"
    "os"
    "sync"
    "syscall"
    "os/exec"
    "os/signal"
    "path/filepath"
    "github.com/SenzdettaCore/blsys/utils"
    "github.com/SenzdettaCore/blsys/utils/invinput"
)

func Execute(args []string) {
    if len(args) == 0 {
        invinput.MissingArgument()
        os.Exit(1)
    }

    forwardedArgs := args

    binPath, cleanupDir, err := extractKilo()
    if err != nil {
        utils.Error(err)
        return
    }

    var once sync.Once
    cleanup := func() {
        once.Do(
            func() {
                _ = os.RemoveAll(cleanupDir)
                blsysDir := filepath.Join(os.TempDir(), "blsys")
                if _, err := os.Stat(blsysDir); err == nil {
                    _ = os.RemoveAll(blsysDir)
                }
            },
        )
    }

    inAltScreen := false
    var screenMu sync.Mutex

    enterAltScreen := func() {
        screenMu.Lock()
        defer screenMu.Unlock()
        if !inAltScreen {
            _, _ = fmt.Fprint(
                os.Stdout,
                altScreenEnter,
            )
            inAltScreen = true
        }
    }

    exitAltScreen := func() {
        screenMu.Lock()
        defer screenMu.Unlock()
        if inAltScreen {
            _, _ = fmt.Fprint(
                os.Stdout,
                altScreenExit,
            )
            inAltScreen = false
        }
    }

    defer cleanup()
    defer exitAltScreen()

    cmd := exec.Command(binPath, forwardedArgs...)
    cmd.Stdin = os.Stdin
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr

    sigCh := make(chan os.Signal, 1)
    signal.Notify(
        sigCh,
        syscall.SIGINT, syscall.SIGTERM,
    )
    defer signal.Stop(sigCh)

    doneCh := make(chan struct{})
    defer close(doneCh)

    sigExitCode := 0
    var sigMu sync.Mutex
    go func() {
        select {
            case sig := <-sigCh:
                if cmd.Process != nil {
                    _ = cmd.Process.Signal(sig)
                }

                cleanup()
                exitAltScreen()

                sigMu.Lock()
                sigExitCode = 128 + int(
                    sig.(syscall.Signal),
                )
                sigMu.Unlock()
            case <-doneCh:
        }
    }()

    enterAltScreen()
    runErr := cmd.Run()

    exitAltScreen()
    cleanup()

    sigMu.Lock()
    forcedCode := sigExitCode
    sigMu.Unlock()

    if forcedCode != 0 {
        os.Exit(forcedCode)
    }

    if runErr != nil {
        var exitErr *exec.ExitError
        if errors.As(runErr, &exitErr) {
            os.Exit(exitErr.ExitCode())
        }

        utils.Error(
            fmt.Errorf(
                "failed to run kilo (%w)",
                runErr,
            ),
        )
    }
}

// Copyright (c) 2026 Senzdetta