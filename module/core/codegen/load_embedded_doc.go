// https://github.com/SenzdettaCore/blsys

package codegen

import (
    "path"
    "strings"
    "io/fs"
    "path/filepath"
)

func loadEmbeddedDoc(name string, noExt bool) ([]byte, error) {
    fileName := name
    if !noExt && filepath.Ext(name) == "" {
        fileName = name + ".doc"
    }

    targetPath := path.Join(
        "docs",
        filepath.ToSlash(fileName),
    )

    raw, err := fs.ReadFile(embeddedDocs, targetPath)
    if err != nil {
        return nil, err
    }

    if strings.HasSuffix(strings.ToLower(fileName), ".doc") {
        return renderDoc(raw), nil
    }

    return raw, nil
}

// Copyright (c) 2026 Senzdetta