// https://github.com/SenzdettaCore/blsys

package gitclone

import (
    "strings"
    "os"
)

func newCleanupController(targetDir string) *cleanupController {
    return &cleanupController{
        targetDir: strings.TrimSpace(targetDir),
        stopCh: make(chan os.Signal, 1),
    }
}

// Copyright (c) 2026 Senzdetta