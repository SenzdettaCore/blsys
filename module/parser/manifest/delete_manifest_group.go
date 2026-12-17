// https://github.com/SenzdettaCore/blsys

package manifest

import (
    "os"
    "fmt"
    "strings"
)

func deleteManifestGroup(filePath, targetGroup string) error {
    targetGroup = strings.TrimSpace(targetGroup)
    if targetGroup == "" {
        return fmt.Errorf(
            "invalid group name",
        )
    }

    contentBytes, err := os.ReadFile(filePath)
    if err != nil {
        return err
    }

    lines := strings.Split(
        strings.ReplaceAll(
            string(contentBytes),
            "\r\n", "\n",
        ), "\n",
    )

    var (
        inTargetGroup bool
        found bool
        outLines []string
    )

    for _, line := range lines {
        trimmed := strings.TrimSpace(line)

        if !inTargetGroup && strings.HasPrefix(
            trimmed, "group",
        ) {
            fields := strings.Fields(trimmed)
            if len(fields) >= 2 {
                g := strings.TrimSuffix(
                    fields[1], ":",
                )

                if g == targetGroup {
                    found = true
                    if !strings.Contains(
                        trimmed, "}",
                    ) {
                        inTargetGroup = true
                    }
                    continue
                }
            }
        }

        if inTargetGroup {
            if trimmed == "}" || strings.HasSuffix(
                trimmed, "}",
            ) {
                inTargetGroup = false
            }
            continue
        }

        outLines = append(outLines, line)
    }

    if !found {
        return fmt.Errorf(
            "group %q not found",
            targetGroup,
        )
    }

    var cleaned []string
    for _, l := range outLines {
        if strings.TrimSpace(l) == "" &&
            len(cleaned) > 0 &&
            strings.TrimSpace(
                cleaned[len(cleaned)-1],
            ) == "" {
                continue
        }
        cleaned = append(cleaned, l)
    }

    finalStr := strings.Join(cleaned, "\n")
    if !strings.HasSuffix(finalStr, "\n") {
        finalStr += "\n"
    }

    return os.WriteFile(
        filePath,
        []byte(finalStr),
        0644,
    )
}

// Copyright (c) 2026 Senzdetta