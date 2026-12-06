// https://github.com/SenzdettaCore/blsys

package cat

import (
    "bufio"
    "fmt"
    "io"
    "os"
    "strings"
    "github.com/SenzdettaCore/blsys/utils"
    "github.com/SenzdettaCore/blsys/utils/invinput"
)

func Execute(args []string) {
    var (
        targetFile string
        showMode string
        lineNumber bool
    )

    for i := 0; i < len(args); i++ {
        switch args[i] {
            case "--cat":
                if i+1 < len(args) {
                    targetFile = args[i+1]
                    i++
                }
            case "--show":
                if i+1 < len(args) {
                    showMode = strings.ToLower(args[i+1])
                    i++
                } else {
                    utils.Error(
                        fmt.Errorf(
                            "--show requires a mode argument",
                        ),
                    )
                    return
                }
            case "--number":
                lineNumber = true
            default:
                if targetFile == "" && !strings.HasPrefix(
                    args[i], "-",
                ) {
                    targetFile = args[i]
                }
        }
    }

    if targetFile == "" {
        invinput.MissingArgument()
        os.Exit(1)
    }

    if showMode != "" {
        switch showMode {
            case "all",
                "nonprinting",
                "zerowidth",
                "tabs",
                "space",
                "end":
            default:
                utils.Error(
                    fmt.Errorf(
                        "invalid show mode: --show %q",
                        showMode,
                    ),
                )
                return
        }
    }

    file, err := os.Open(targetFile)
    if err != nil {
        utils.Error(
            fmt.Errorf(
                "failed to open file %q (%w)",
                targetFile,
                err,
            ),
        )
        return
    }
    defer file.Close()

    info, err := file.Stat()
    if err == nil && info.IsDir() {
        utils.Error(
            fmt.Errorf(
                "%q is a directory",
                targetFile,
            ),
        )
        return
    }

    reader := bufio.NewReader(file)
    lineIdx := 1

    for {
        rawLine, readErr := reader.ReadString('\n')
        if len(rawLine) == 0 && readErr != nil {
            if readErr == io.EOF {
                break
            }

            utils.Error(
                fmt.Errorf(
                    "failed reading file %q (%w)",
                    targetFile,
                    readErr,
                ),
            )

            return
        }

        hasNewline := strings.HasSuffix(rawLine, "\n")
        content := strings.TrimSuffix(rawLine, "\n")

        out := transformLine(content, hasNewline, showMode)
        if lineNumber {
            fmt.Printf(
                "%6d  %s",
                lineIdx, out,
            )
            lineIdx++
        } else {
            fmt.Print(out)
        }

        if readErr == io.EOF {
            break
        }
    }
}

// Copyright (c) 2026 Senzdetta