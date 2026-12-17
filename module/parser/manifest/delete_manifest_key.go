// https://github.com/SenzdettaCore/blsys

package manifest

import (
    "os"
    "fmt"
    "strings"
)

func deleteManifestKey(filePath, targetKey string) error {
    groupName, keyName := splitGroupAndKey(targetKey)
    if keyName == "" {
        return fmt.Errorf(
            "invalid key %q",
            targetKey,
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
        currentGroup string
        inArrayBlock bool
        deleted bool
        outLines []string
    )

    for _, line := range lines {
        trimmed := strings.TrimSpace(line)

        if inArrayBlock {
            if strings.Contains(trimmed, "]") {
                inArrayBlock = false
            }
            continue
        }

        if strings.HasPrefix(trimmed, "group") {
            fields := strings.Fields(trimmed)
            if len(fields) >= 2 {
                currentGroup = strings.TrimSuffix(
                    fields[1], ":",
                )
            }

            if strings.Contains(trimmed, "}") {
                currentGroup = ""
            }

            outLines = append(outLines, line)
            continue
        }

        if trimmed == "}" {
            currentGroup = ""
            outLines = append(outLines, line)
            continue
        }

        if currentGroup == groupName && strings.Contains(
            trimmed, ":",
        ) {
            parts := strings.SplitN(trimmed, ":", 2)
            k := strings.TrimSpace(parts[0])
            if k == keyName {
                valPart := strings.TrimSpace(parts[1])
                if strings.HasPrefix(
                    valPart, "[",
                ) && !strings.Contains(
                    valPart, "]",
                ) {
                    inArrayBlock = true
                }
                deleted = true
                continue
            }
        }

        outLines = append(outLines, line)
    }

    if !deleted {
        return fmt.Errorf(
            "key %q not found",
            targetKey,
        )
    }

    finalStr := strings.Join(outLines, "\n")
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