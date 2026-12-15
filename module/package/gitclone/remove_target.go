// https://github.com/SenzdettaCore/blsys

package gitclone

import (
    "os"
    "path/filepath"
)

func (c *cleanupController) removeTarget() {
    if c == nil || c.targetDir == "" {
        return
    }

    cleanTarget := filepath.Clean(c.targetDir)
    cleanTemp := filepath.Clean(os.TempDir())

    if (cleanTarget == "/" ||
        cleanTarget == "." ||
        cleanTarget == cleanTemp) {
            return
    }

    c.once.Do(
        func() {
            _ = os.RemoveAll(cleanTarget)
        },
    )
}

// Copyright (c) 2026 Senzdetta