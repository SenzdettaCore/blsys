// https://github.com/SenzdettaCore/blsys

package gitclone

import (
    "os/signal"
)

func (c *cleanupController) stopSignalTrap() {
    if c == nil || c.stopCh == nil {
        return
    }

    signal.Stop(c.stopCh)
    close(c.stopCh)
}

// Copyright (c) 2026 Senzdetta