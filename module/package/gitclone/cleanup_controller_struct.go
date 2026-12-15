// https://github.com/SenzdettaCore/blsys

package gitclone

import (
    "os"
    "sync"
)

type cleanupController struct {
    once sync.Once
    targetDir string
    stopCh chan os.Signal
}

// Copyright (c) 2026 Senzdetta