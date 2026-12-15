// https://github.com/SenzdettaCore/blsys

package install

import (
    "os/exec"
)

func dsbn() string {
    hasCmd := func(name string) bool {
        _, err := exec.LookPath(name)
        return err == nil
    }

    if hasCmd("pacman") {
        if hasCmd("paru") {
            return "paru"
        }

        if hasCmd("yay") {
            return "yay"
        }

        return "pacman"
    }

    if hasCmd("apt") {
        return "apt"
    }

    if hasCmd("dnf") {
        return "dnf"
    }

    if hasCmd("zypper") {
        return "zypper"
    }

    if hasCmd("apk") {
        return "apk"
    }

    if hasCmd("flatpak") {
        return "flatpak"
    }

    if hasCmd("snap") {
        return "snap"
    }

    return "system"
}

// Copyright (c) 2026 Senzdetta