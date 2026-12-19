// https://github.com/SenzdettaCore/blsys

package codegen

import (
    "fmt"
    "os"
    "strings"
    "github.com/SenzdettaCore/blsys/utils"
    "github.com/SenzdettaCore/blsys/utils/invinput"
)

func Execute(args []string) {
    if len(args) == 0 {
        invinput.MissingArgument()
        os.Exit(1)
    }

    var (
        rawInput string
        noExt bool
        readDoc bool
    )

    for i := 0; i < len(args); i++ {
        switch args[i] {
            case "--list":
                listEmbeddedScripts()
                return
            case "--noext":
                noExt = true
            case "--readdoc":
                readDoc = true
            default:
                if len(
                    args[i],
                ) > 0 && args[i][0] != '-' && rawInput == "" {
                    rawInput = args[i]
                } else if len(args[i]) > 0 && args[i][0] == '-' {
                    invinput.InvalidOption(
                        fmt.Sprintf(
                            "--codegen %s",
                            args[i],
                        ),
                    )
                    os.Exit(1)
                }
        }
    }

    if strings.TrimSpace(rawInput) == "" {
        invinput.MissingArgument()
        os.Exit(1)
    }

    sourceType, sourceTarget := parseSource(rawInput)
    if strings.TrimSpace(sourceTarget) == "" {
        invinput.MissingArgument()
        os.Exit(1)
    }

    if readDoc && sourceType != "imod" {
        utils.Error(
            fmt.Errorf(
                "--readdoc is only supported for imod, got %s",
                sourceType,
            ),
        )
        os.Exit(1)
    }

    var (
        content []byte
        err error
    )

    if readDoc {
        content, err = loadEmbeddedDoc(sourceTarget, noExt)
    } else {
        switch sourceType {
            case "imod":
                content, err = loadEmbedded(sourceTarget, noExt)
            case "xmod":
                content, err = loadLocal(sourceTarget, noExt)
            case "netmod":
                content, err = loadRemote(sourceTarget, noExt)
            default:
                utils.Error(
                    fmt.Errorf(
                        "invalid module type: %s",
                        sourceType,
                    ),
                )
                os.Exit(1)
        }
    }

    if err != nil {
        utils.Error(
            fmt.Errorf(
                "script: %s (%w)",
                rawInput, err,
            ),
        )
        os.Exit(1)
    }

    _, _ = os.Stdout.Write(content)
}

// Copyright (c) 2026 Senzdetta