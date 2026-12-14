// https://github.com/SenzdettaCore/blsys

package install

func injectInstallRuntime(origContent string) string {
    body := stripShebangAndRuntime(origContent)
    block := buildRuntimeBlock()

    if body == "" {
        return shebangLine + "\n\n" + block + "\n"
    }

    return shebangLine + "\n\n" + block + "\n\n" + body
}

// Copyright (c) 2026 Senzdetta