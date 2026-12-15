// https://github.com/SenzdettaCore/blsys

package arch

import (
    "strings"
)

func normalizeArch(machine string, kernel string) string {
    m := strings.ToLower(
        strings.TrimSpace(machine),
    )

    switch m {
        case "arm64", "aarch64":
            return "aarch64"
        case "armv6l", "armv6a":
            return "armv6l"
        case "arm", "arm32", "armv7l", "armv7a", "armhf":
            return "armv7l"
        case "armv8l", "armv8a":
            if kernel == "32" {
                return "armv7l"
            }

            if kernel == "64" {
                return "aarch64"
            }

            return m
        case "386", "i386", "i686":
            return "i686"
        case "amd64", "x86_64":
            return "x86_64"
        case "riscv", "riscv32":
            return "riscv"
        case "mips", "mips32", "mipseb":
            return "mips"
        case "mipsle", "mips32le", "mips32el":
            return "mipsle"
        default:
            return m
    }
}

// Copyright (c) 2026 Senzdetta