// https://github.com/SenzdettaCore/blsys

package libtype

import (
    "runtime"
    "strings"
)

func detectNativeOSType() string {
    switch runtime.GOOS {
        case "darwin":
            return "darwin"
        case "windows":
            return "windows"
        case "android":
            return resolveAndroidTermux("android")
        case "linux":
            if osType := dotfor(
                "/etc/os-release",
            ); osType != "" && osType != "linux" {
                return osType
            }

            if isTermuxEnv() {
                return "termux"
            }

            return "linux"
        default:
            return strings.ToLower(
                runtime.GOOS,
            )
    }
}

// Copyright (c) 2026 Senzdetta