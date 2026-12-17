// https://github.com/SenzdettaCore/blsys

package manifest

import (
    "os"
    "fmt"
    "strings"
)

func setManifestKey(filePath, targetKey, rawVal string) error {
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

    formattedVal := formatManifestValue(rawVal)

    groupName, keyName := splitGroupAndKey(targetKey)
    if keyName == "" {
        return fmt.Errorf(
            "invalid key %q",
            targetKey,
        )
    }

    var (
        currentGroup string
        inArrayBlock bool
        updated bool
        groupFound bool
        outLines []string
    )

    for i := 0; i < len(lines); i++ {
        line := lines[i]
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
                g := strings.TrimSuffix(fields[1], ":")
                currentGroup = g
                if groupName != "" && g == groupName {
                    groupFound = true
                }
            }

            if strings.Contains(trimmed, "}") {
                currentGroup = ""
            }

            outLines = append(outLines, line)
            continue
        }

        if trimmed == "}" {
            if (groupName != "" &&
                currentGroup == groupName &&
                !updated) {
                    outLines = append(
                        outLines,
                        fmt.Sprintf(
                            "    %s: %s",
                            keyName, formattedVal,
                        ),
                    )
                    updated = true
            }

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
                indent := line[:len(line)-len(
                    strings.TrimLeft(
                        line,
                        " \t",
                    ),
                )]

                outLines = append(
                    outLines,
                    fmt.Sprintf(
                        "%s%s: %s",
                        indent, keyName, formattedVal,
                    ),
                )

                updated = true
                if strings.HasPrefix(
                    valPart, "[",
                ) && !strings.Contains(
                    valPart, "]",
                ) {
                    inArrayBlock = true
                }
                continue
            }
        }

        outLines = append(outLines, line)
    }

    if !updated {
        if groupName != "" {
            if !groupFound {
                outLines = append(
                    outLines,
                    "",
                    fmt.Sprintf(
                        "group %s {",
                        groupName,
                    ),
                    fmt.Sprintf(
                        "    %s: %s",
                        keyName, formattedVal,
                    ),
                    "}",
                )
            } else {
                outLines = append(
                    outLines,
                    fmt.Sprintf(
                        "    %s: %s",
                        keyName, formattedVal,
                    ),
                )
            }
        } else {
            outLines = append(
                outLines,
                fmt.Sprintf(
                    "%s: %s",
                    keyName, formattedVal,
                ),
            )
        }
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