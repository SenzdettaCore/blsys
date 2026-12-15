// https://github.com/SenzdettaCore/blsys

package regex

import (
    "bufio"
    "fmt"
    "io"
    "os"
    "regexp"
    "strings"
    "github.com/SenzdettaCore/blsys/utils"
    "github.com/SenzdettaCore/blsys/utils/invinput"
)

func Execute(args []string) {
    var (
        pattern string
        replacement string
        hasReplace bool
        targetString string
        hasString bool
        useStdin bool
    )

    for i := 0; i < len(args); i++ {
        switch args[i] {
            case "--regex":
                if i+1 < len(args) {
                    pattern = args[i+1]
                    i++
                }
            case "--string":
                if i+1 < len(args) {
                    targetString = args[i+1]
                    hasString = true
                    i++
                } else {
                    invinput.MissingArgument()
                    return
                }
            case "--replace":
                if i+1 < len(args) {
                    replacement = args[i+1]
                    hasReplace = true
                    i++
                } else {
                    invinput.MissingArgument()
                    return
                }
            case "--stdin":
                useStdin = true
            default:
                if pattern == "" && !strings.HasPrefix(
                    args[i], "-",
                ) {
                    pattern = args[i]
                } else if !hasString && !useStdin && !strings.HasPrefix(
                    args[i], "-",
                ) {
                    targetString = args[i]
                    hasString = true
                }
        }
    }

    if pattern == "" {
        invinput.MissingArgument()
        os.Exit(1)
    }

    if useStdin && hasString {
        utils.Error(
            fmt.Errorf(
                "--string cannot be used together with --stdin",
            ),
        )
        return
    }

    if !useStdin && !hasString {
        utils.Error(
            fmt.Errorf(
                "--string is required when --stdin is not used",
            ),
        )
        return
    }

    re, err := regexp.Compile(pattern)
    if err != nil {
        utils.Error(
            fmt.Errorf(
                "invalid regex pattern %q (%w)",
                pattern,
                err,
            ),
        )
        return
    }

    if useStdin {
        info, err := os.Stdin.Stat()
        if err == nil && (info.Mode()&os.ModeCharDevice) != 0 {
            utils.Error(
                fmt.Errorf(
                    "--stdin expects piped or redirected standard input",
                ),
            )
            return
        }

        reader := bufio.NewReader(os.Stdin)
        for {
            line, readErr := reader.ReadString('\n')
            if len(line) == 0 && readErr != nil {
                if readErr == io.EOF {
                    break
                }

                utils.Error(
                    fmt.Errorf(
                        "failed reading from stdin: %w",
                        readErr,
                    ),
                )

                return
            }

            cleanLine := strings.TrimSuffix(line, "\n")
            cleanLine = strings.TrimSuffix(cleanLine, "\r")
            processLine(
                re, cleanLine,
                hasReplace, replacement,
            )

            if readErr == io.EOF {
                break
            }
        }
        return
    }

    processLine(
        re, targetString,
        hasReplace, replacement,
    )
}

// Copyright (c) 2026 Senzdetta