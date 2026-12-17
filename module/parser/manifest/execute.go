// https://github.com/SenzdettaCore/blsys

package manifest

import (
    "fmt"
    "os"
    "strings"
    "github.com/SenzdettaCore/blsys/utils"
    "github.com/SenzdettaCore/blsys/utils/invinput"
)

func Execute(args []string) {
    var (
        manifestFile string
        getKey string
        setKey string
        setVal string
        chGroupOld string
        chGroupNew string
        chKeyOld string
        chKeyNew string
        delGroup string
        delKey string
        posArgs []string
    )

    for i := 0; i < len(args); i++ {
        switch args[i] {
            case "--manifest":
                if i+1 >= len(args) {
                    invinput.MissingArgument()
                    os.Exit(1)
                }

                i++
                manifestFile = args[i]
            case "--get":
                if i+1 >= len(args) {
                    invinput.MissingArgument()
                    os.Exit(1)
                }

                i++
                getKey = args[i]
            case "--set":
                if i+2 >= len(args) {
                    invinput.MissingArgument()
                    os.Exit(1)
                }

                setKey = args[i+1]
                setVal = args[i+2]

                i += 2
            case "--chgroup":
                if i+2 >= len(args) {
                    invinput.MissingArgument()
                    os.Exit(1)
                }

                chGroupOld = args[i+1]
                chGroupNew = args[i+2]

                i += 2
            case "--chkey":
                if i+2 >= len(args) {
                    invinput.MissingArgument()
                    os.Exit(1)
                }

                chKeyOld = args[i+1]
                chKeyNew = args[i+2]

                i += 2
            case "--delgroup":
                if i+1 >= len(args) {
                    invinput.MissingArgument()
                    os.Exit(1)
                }

                i++
                delGroup = args[i]
            case "--delkey":
                if i+1 >= len(args) {
                    invinput.MissingArgument()
                    os.Exit(1)
                }

                i++
                delKey = args[i]
            default:
                if !strings.HasPrefix(args[i], "-") {
                    posArgs = append(
                        posArgs, args[i],
                    )
                }
        }
    }

    if manifestFile == "" && len(posArgs) > 0 {
        manifestFile = posArgs[0]
    }

    if manifestFile == "" {
        invinput.MissingArgument()
        os.Exit(1)
    }

    opCount := 0
    if getKey != "" {
        opCount++
    }

    if setKey != "" {
        opCount++
    }

    if chGroupOld != "" {
        opCount++
    }

    if chKeyOld != "" {
        opCount++
    }

    if delGroup != "" {
        opCount++
    }

    if delKey != "" {
        opCount++
    }

    if opCount == 0 && len(posArgs) >= 2 {
        getKey = posArgs[1]
        opCount = 1
    }

    if opCount != 1 {
        invinput.MissingArgument()
        os.Exit(1)
    }

    if getKey != "" {
        data, err := parseManifestFile(manifestFile)
        if err != nil {
            utils.Error(
                fmt.Errorf(
                    "failed to parse manifest (%w)",
                    err,
                ),
            )
            os.Exit(1)
        }

        val, exists := data[getKey]
        if !exists {
            os.Exit(1)
        }

        fmt.Print(val)
        return
    }

    if setKey != "" {
        if err := setManifestKey(
            manifestFile, setKey, setVal,
        ); err != nil {
            utils.Error(
                fmt.Errorf(
                    "failed to set manifest key (%w)",
                    err,
                ),
            )
            os.Exit(1)
        }
        return
    }

    if chGroupOld != "" {
        if err := renameManifestGroup(
            manifestFile, chGroupOld, chGroupNew,
        ); err != nil {
            utils.Error(
                fmt.Errorf(
                    "failed to rename group (%w)",
                    err,
                ),
            )
            os.Exit(1)
        }
        return
    }

    if chKeyOld != "" {
        if err := renameManifestKey(
            manifestFile, chKeyOld, chKeyNew,
        ); err != nil {
            utils.Error(
                fmt.Errorf(
                    "failed to rename key (%w)",
                    err,
                ),
            )
            os.Exit(1)
        }
        return
    }

    if delGroup != "" {
        if err := deleteManifestGroup(
            manifestFile, delGroup,
        ); err != nil {
            utils.Error(
                fmt.Errorf(
                    "failed to delete group (%w)",
                    err,
                ),
            )
            os.Exit(1)
        }
        return
    }

    if delKey != "" {
        if err := deleteManifestKey(
            manifestFile, delKey,
        ); err != nil {
            utils.Error(
                fmt.Errorf(
                    "failed to delete key (%w)",
                    err,
                ),
            )
            os.Exit(1)
        }
        return
    }
}

// Copyright (c) 2026 Senzdetta