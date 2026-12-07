// https://github.com/SenzdettaCore/blsys

package help

type ModInfoBlock struct {
    Name string `hcl:"name,label"`
    Flag string `hcl:"flag"`
    Args string `hcl:"args,optional"`
    Desc string `hcl:"desc"`
    Example []string `hcl:"example,optional"`
}

// Copyright (c) 2026 Senzdetta