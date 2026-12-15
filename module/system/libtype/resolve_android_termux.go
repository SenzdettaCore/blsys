// https://github.com/SenzdettaCore/blsys

package libtype

func resolveAndroidTermux(fallback string) string {
    if isTermuxEnv() {
        return "termux"
    }
    return fallback
}

// Copyright (c) 2026 Senzdetta