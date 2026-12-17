// https://github.com/SenzdettaCore/blsys

package manifest

import (
    "os"
    "fmt"
    "strings"
)

func renameManifestGroup(
    filePath, oldGroup, newGroup string,
) error {
    oldGroup = strings.TrimSpace(oldGroup)
    newGroup = strings.TrimSpace(newGroup)
    if oldGroup == "" || newGroup == "" {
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

    found := false
    for i, line := range lines {
        trimmed := strings.TrimSpace(line)
        if !strings.HasPrefix(trimmed, "group") {
            continue
        }

        fields := strings.Fields(trimmed)
        if len(fields) >= 2 {
            g := strings.TrimSuffix(fields[1], ":")
            if g == oldGroup {
                lines[i] = strings.Replace(
                    line, oldGroup,
                    newGroup, 1,
                )
                found = true
            }
        }
    }

    if !found {
        return fmt.Errorf(
            "group %q not found",
            oldGroup,
        )
    }

    finalStr := strings.Join(lines, "\n")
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