// https://github.com/SenzdettaCore/blsys

package cat

import (
    "fmt"
    "os"
    "strings"
    "github.com/SenzdettaCore/blsys/utils"
    "github.com/SenzdettaCore/blsys/utils/invinput"
)

func Execute(args []string) {
    var (
        targetFile string
        rawShow string
        lineNumber bool
        useStdin bool
    )

    for i := 0; i < len(args); i++ {
        switch args[i] {
            case "--cat":
                if i+1 < len(args) {
                    targetFile = args[i+1]
                    i++
                } else {
                    invinput.MissingArgument()
                    return
                }
            case "--show":
                if i+1 < len(args) {
                    rawShow = strings.ToLower(
                        strings.TrimSpace(args[i+1]),
                    )

                    i++

                    for i+1 < len(args) {
                        next := strings.ToLower(
                            strings.TrimSpace(args[i+1]),
                        )

                        if strings.HasSuffix(
                            rawShow, ",",
                        ) || isKnownShowToken(next) {
                            rawShow += "," + next
                            i++
                        } else {
                            break
                        }
                    }
                } else {
                    invinput.MissingArgument()
                    return
                }
            case "--number":
                lineNumber = true
            case "--stdin":
                useStdin = true
            default:
                if targetFile == "" && !strings.HasPrefix(
                    args[i], "-",
                ) {
                    targetFile = args[i]
                }
        }
    }

    if useStdin && targetFile != "" {
        utils.Error(
            fmt.Errorf(
                "--cat cannot be used together with --stdin",
            ),
        )
        return
    }

    if !useStdin && targetFile == "" {
        invinput.MissingArgument()
        os.Exit(1)
    }

    opts, err := parseShowOptions(rawShow)
    if err != nil {
        utils.Error(err)
        return
    }

    if useStdin {
        info, statErr := os.Stdin.Stat()
        if statErr == nil && (info.Mode()&os.ModeCharDevice) != 0 {
            utils.Error(
                fmt.Errorf(
                    "--stdin expects piped or redirected standard input",
                ),
            )
            return
        }

        if err := streamLines(
            os.Stdin, "stdin",
            opts, lineNumber,
        ); err != nil {
            utils.Error(err)
        }
        return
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

    if err := streamLines(
        file, targetFile,
        opts, lineNumber,
    ); err != nil {
        utils.Error(err)
    }
}

// Copyright (c) 2026 Senzdetta