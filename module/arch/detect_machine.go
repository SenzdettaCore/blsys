// https://github.com/SenzdettaCore/blsys

package arch

import (
    "syscall"
    "runtime"
    "strings"
)

func detectMachine() string {
    var uts syscall.Utsname
    if err := syscall.Uname(&uts); err == nil {
        machine := strings.TrimSpace(
            cstrgo(uts.Machine[:]),
        )

        if machine != "" {
            return machine
        }
    }
    return runtime.GOARCH
}

// Copyright (c) 2026 Senzdetta