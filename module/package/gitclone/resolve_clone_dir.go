// https://github.com/SenzdettaCore/blsys

package gitclone

import (
    "os"
    "path"
    "strings"
    "path/filepath"
)

func resolveCloneDir(remote string) string {
    clean := strings.TrimSpace(remote)
    clean = strings.TrimSuffix(clean, ".git")

    if strings.Contains(
        clean, ":",
    ) && !strings.Contains(
        clean, "://",
    ) {
        parts := strings.SplitN(clean, ":", 2)
        hostPart := parts[0]

        if atIdx := strings.LastIndex(
            hostPart, "@",
        ); atIdx != -1 {
            hostPart = hostPart[atIdx+1:]
        }

        clean = path.Join(
            hostPart, parts[1],
        )
    }

    if idx := strings.Index(clean, "://"); idx != -1 {
        clean = clean[idx+3:]
    }

    clean = strings.Trim(clean, "/")
    segments := strings.Split(clean, "/")

    baseURL := path.Base(clean)
    if baseURL == "" || baseURL == "." {
        baseURL = "repo"
    }

    basename := "repo"
    if len(segments) >= 2 {
        basename = segments[len(segments)-2]
    } else if len(segments) == 1 && segments[0] != "" {
        basename = segments[0]
    }

    sanitize := func(s string) string {
        replacer := strings.NewReplacer(
            "/", "_",
            "\\", "_",
            ":", "_",
            "@", "_",
            " ", "_",
        )

        out := strings.Trim(replacer.Replace(s), "_")
        if out == "" {
            return "unknown"
        }

        return out
    }

    folderName := sanitize(basename) + "_" + sanitize(baseURL)
    return filepath.Join(
        os.TempDir(),
        "blsys-gitclone-state",
        folderName,
    )
}

// Copyright (c) 2026 Senzdetta