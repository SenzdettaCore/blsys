// https://github.com/SenzdettaCore/blsys

package manifest

import (
    "os"
    "fmt"
    "strings"
)

func renameManifestKey(
    filePath, oldTarget, newTarget string,
) error {
    oldGroup, oldKey := splitGroupAndKey(oldTarget)
    newGroup, newKey := splitGroupAndKey(newTarget)

    if oldKey == "" || newKey == "" {
        return fmt.Errorf(
            "invalid key name",
        )
    }

    if newGroup != "" && oldGroup != "" && newGroup != oldGroup {
        return fmt.Errorf(
            "cannot move key across different groups (%q -> %q)",
            oldGroup, newGroup,
        )
    }

    if newGroup != "" && oldGroup == "" {
        oldGroup = newGroup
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
        found bool
        outLines []string
    )

    for _, line := range lines {
        trimmed := strings.TrimSpace(line)

        if inArrayBlock {
            if strings.Contains(trimmed, "]") {
                inArrayBlock = false
            }

            outLines = append(outLines, line)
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

        if currentGroup == oldGroup && strings.Contains(
            trimmed, ":",
        ) {
            parts := strings.SplitN(line, ":", 2)
            keyTrimmed := strings.TrimSpace(parts[0])
            if keyTrimmed == oldKey {
                leading := parts[0][:len(parts[0])-len(
                    strings.TrimLeft(
                        parts[0],
                        " \t",
                    ),
                )]

                trailing := parts[0][len(
                    strings.TrimRight(
                        parts[0],
                        " \t",
                    ),
                ):]

                line = leading +
                    newKey +
                    trailing +
                    ":" +
                    parts[1]

                found = true

                valTrimmed := strings.TrimSpace(parts[1])
                if strings.HasPrefix(
                    valTrimmed, "[",
                ) && !strings.Contains(
                    valTrimmed, "]",
                ) {
                    inArrayBlock = true
                }
            }
        }

        outLines = append(outLines, line)
    }

    if !found {
        return fmt.Errorf(
            "key %q not found",
            oldTarget,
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