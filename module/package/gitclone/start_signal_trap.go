// https://github.com/SenzdettaCore/blsys

package gitclone

import (
    "os"
    "syscall"
    "os/signal"
)

func (c *cleanupController) startSignalTrap(
    onSignalExit func(exitCode int),
) {
    if c == nil {
        return
    }

    signal.Notify(
        c.stopCh,
        syscall.SIGINT,
        syscall.SIGTERM,
    )

    go func() {
        sig, ok := <-c.stopCh
        if !ok {
            return
        }

        c.removeTarget()

        exitCode := 1
        switch sig {
            case syscall.SIGINT:
                exitCode = 130
            case syscall.SIGTERM:
                exitCode = 143
        }

        if onSignalExit != nil {
            onSignalExit(exitCode)
        } else {
            os.Exit(exitCode)
        }
    }()
}

// Copyright (c) 2026 Senzdetta