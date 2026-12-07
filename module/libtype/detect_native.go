// https://github.com/SenzdettaCore/blsys

package libtype

import (
    "bytes"
    "os"
    "os/exec"
    "path/filepath"
    "runtime"
    "strings"
)

func detectNative() string {
    switch runtime.GOOS {
        case "darwin":
            return "darwin"
        case "windows":
            return "windows"
        case "android":
            return "bionic"
    }

    if runtime.GOOS != "linux" {
        return strings.ToLower(runtime.GOOS)
    }

    muslMatches, _ := filepath.Glob("/lib/ld-musl-*.so*")
    if len(muslMatches) == 0 {
        muslMatches, _ = filepath.Glob(
            "/usr/lib/ld-musl-*.so*",
        )
    }

    if len(muslMatches) > 0 {
        return "musl"
    }

    if mapsData, err := os.ReadFile(
        "/proc/self/maps",
    ); err == nil {
        mapsStr := string(mapsData)
        switch {
            case strings.Contains(mapsStr, "musl"):
                return "musl"
            case strings.Contains(
                mapsStr, "libc.so.6",
            ) || strings.Contains(mapsStr, "libc-"):
                return "gnu"
            case strings.Contains(mapsStr, "uClibc"):
                return "uclibc"
            case strings.Contains(mapsStr, "bionic"):
                return "bionic"
        }
    }

    if lddPath, err := exec.LookPath("ldd"); err == nil {
        if info, err := os.Stat(
            lddPath,
        ); err == nil && info.Mode(
        ).IsRegular(
        ) && info.Mode(
        ).Perm(
        )&0111 != 0 {
            if out, err := exec.Command(
                lddPath, "--version",
            ).CombinedOutput(); err == nil {
                firstLine := strings.TrimSpace(
                    strings.SplitN(
                        string(
                            bytes.TrimSpace(out),
                        ), "\n", 2,
                    )[0],
                )

                lower := strings.ToLower(firstLine)

                switch {
                    case strings.Contains(
                        lower, "musl",
                    ):
                        return "musl"
                    case strings.Contains(
                        lower, "gnu",
                    ) || strings.Contains(
                        lower, "glibc",
                    ):
                        return "gnu"
                }
            }
        }
    }

    glibcLoaders := []string{
        "/lib64/ld-linux-x86-64.so.2",
        "/lib/x86_64-linux-gnu/ld-linux-x86-64.so.2",
        "/lib/aarch64-linux-gnu/ld-linux-aarch64.so.1",
        "/lib64/ld-linux-aarch64.so.1",
    }

    for _, p := range glibcLoaders {
        if _, err := os.Stat(p); err == nil {
            return "gnu"
        }
    }

    return "unknown"
}

// Copyright (c) 2026 Senzdetta