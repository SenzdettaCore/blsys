// https://github.com/SenzdettaCore/blsys

package main

import (
    "os"
    "github.com/SenzdettaCore/blsys/utils/invinput"
    "github.com/SenzdettaCore/blsys/module/core/help"
    "github.com/SenzdettaCore/blsys/module/core/codegen"
    "github.com/SenzdettaCore/blsys/module/core/version"
    "github.com/SenzdettaCore/blsys/module/iofs/copy"
    "github.com/SenzdettaCore/blsys/module/iofs/move"
    "github.com/SenzdettaCore/blsys/module/iofs/remove"
    "github.com/SenzdettaCore/blsys/module/iofs/create"
    "github.com/SenzdettaCore/blsys/module/iofs/fsclear"
    "github.com/SenzdettaCore/blsys/module/iofs/chmod"
    "github.com/SenzdettaCore/blsys/module/iofs/symlink"
    "github.com/SenzdettaCore/blsys/module/iofs/find"
    "github.com/SenzdettaCore/blsys/module/iofs/cat"
    "github.com/SenzdettaCore/blsys/module/iofs/editor"
    "github.com/SenzdettaCore/blsys/module/iofs/shebang"
    "github.com/SenzdettaCore/blsys/module/iofs/head"
    "github.com/SenzdettaCore/blsys/module/net/fhttp"
    "github.com/SenzdettaCore/blsys/module/package/install"
    "github.com/SenzdettaCore/blsys/module/package/goinstall"
    "github.com/SenzdettaCore/blsys/module/package/gitclone"
    "github.com/SenzdettaCore/blsys/module/parser/manifest"
    "github.com/SenzdettaCore/blsys/module/path/lookpath"
    "github.com/SenzdettaCore/blsys/module/path/tmpdir"
    "github.com/SenzdettaCore/blsys/module/path/bindir"
    "github.com/SenzdettaCore/blsys/module/path/optdir"
    "github.com/SenzdettaCore/blsys/module/string/regex"
    "github.com/SenzdettaCore/blsys/module/system/platform"
    "github.com/SenzdettaCore/blsys/module/system/geteuid"
    "github.com/SenzdettaCore/blsys/module/system/runcmd"
    "github.com/SenzdettaCore/blsys/module/system/arch"
    "github.com/SenzdettaCore/blsys/module/system/libtype"
    "github.com/SenzdettaCore/blsys/module/system/getconf"
    "github.com/SenzdettaCore/blsys/module/term/termclear"
)

type CommandFunc func(
    args []string,
)

func main() {
    args := os.Args[1:]
    if len(args) == 0 {
        invinput.MissingArgument()
        os.Exit(1)
    }

    commands := map[string]CommandFunc{
        "--help": help.Execute,
        "--copy": copy.Execute,
        "--move": move.Execute,
        "--remove": remove.Execute,
        "--create": create.Execute,
        "--fsclear": fsclear.Execute,
        "--chmod": chmod.Execute,
        "--symlink": symlink.Execute,
        "--lookpath": lookpath.Execute,
        "--codegen": codegen.Execute,
        "--tmpdir": tmpdir.Execute,
        "--bindir": bindir.Execute,
        "--platform": platform.Execute,
        "--geteuid": geteuid.Execute,
        "--manifest": manifest.Execute,
        "--find": find.Execute,
        "--runcmd": runcmd.Execute,
        "--optdir": optdir.Execute,
        "--install": install.Execute,
        "--fhttp": fhttp.Execute,
        "--cat": cat.Execute,
        "--regex": regex.Execute,
        "--arch": arch.Execute,
        "--editor": editor.Execute,
        "--libtype": libtype.Execute,
        "--goinstall": goinstall.Execute,
        "--gitclone": gitclone.Execute,
        "--shebang": shebang.Execute,
        "--termclear": termclear.Execute,
        "--head": head.Execute,
        "--version": version.Execute,
        "--getconf": getconf.Execute,
    }

    cmdKey := args[0]
    subArgs := args[1:]

    if fn, exists := commands[cmdKey]; exists {
        fn(subArgs)
    } else {
        invinput.InvalidOption(cmdKey)
        os.Exit(1)
    }
}

// Copyright (c) 2026 Senzdetta