// https://github.com/SenzdettaCore/blsys

package help

import (
    "path"
    "fmt"
    "strings"
    "io/fs"
    "github.com/hashicorp/hcl/v2/hclsimple"
)

func loadModInfo() ([]ModInfoBlock, error) {
    var allModules []ModInfoBlock

    err := fs.WalkDir(
        modinfoFS, "msghelp", func(
            p string,
            d fs.DirEntry,
            walkErr error,
        ) error {
            if walkErr != nil {
                return walkErr
            }

            if d.IsDir() {
                return nil
            }

            if !strings.HasSuffix(
                strings.ToLower(d.Name()), ".hcl") {
                return nil
            }

            data, err := modinfoFS.ReadFile(p)
            if err != nil {
                return fmt.Errorf(
                    "read %s (%w)",
                    p, err,
                )
            }

            var fileCfg ModInfoConfig
            if err := hclsimple.Decode(
                path.Base(p), data,
                nil, &fileCfg,
            ); err != nil {
                return fmt.Errorf(
                    "%s (%w)",
                    p, err,
                )
            }

            allModules = append(
                allModules,
                fileCfg.Modules...,
            )

            return nil
        },
    )

    if err != nil {
        return nil, err
    }

    return allModules, nil
}

// Copyright (c) 2026 Senzdetta