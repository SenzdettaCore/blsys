// https://github.com/SenzdettaCore/blsys

package install

import (
    "strings"
)

func parseBackendString(backendStr string) error {
    trimmed := strings.TrimSpace(backendStr)
    if trimmed == "" {
        return nil
    }

    entries, err := splitBackendChain(trimmed)
    if err != nil {
        return err
    }

    for _, entry := range entries {
        entry = strings.TrimSpace(entry)
        if entry == "" {
            continue
        }

        inner, err := unwrapParenDefinition(entry)
        if err != nil {
            return err
        }

        alias, cmd, err := splitAliasAndCommand(inner)
        if err != nil {
            return err
        }

        BackendRegistry[alias] = cmd
    }

    return nil
}

// Copyright (c) 2026 Senzdetta