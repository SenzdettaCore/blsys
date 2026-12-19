// https://github.com/SenzdettaCore/blsys

package help

import (
    "fmt"
    "sort"
    "strings"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func renderModhelp(showinfo, example bool, moduleFilter string) {
    modules, err := loadModInfo()
    if err != nil {
        fmt.Printf(
            "%s[!] %sError to parse: %smsghelp/*.hcl %s(%s%v%s)%s\n",
            color.R, color.N, color.GG, color.DG, color.GG, err, color.DG, color.N,
        )
        return
    }

    if strings.TrimSpace(moduleFilter) != "" {
        var targets []string
        for _, part := range strings.Split(
            moduleFilter, ",",
        ) {
            t := strings.ToLower(
                strings.TrimSpace(part),
            )

            if t != "" {
                targets = append(targets, t)
            }
        }

        var filtered []ModInfoBlock
        for _, m := range modules {
            fullName := strings.ToLower(
                strings.TrimSpace(m.Name),
            )

            groupName := strings.ToLower(
                extractModuleGroup(m.Name),
            )

            baseName := fullName
            if idx := strings.LastIndexByte(
                fullName, '/',
            ); idx != -1 {
                baseName = fullName[idx+1:]
            }

            flagName := strings.ToLower(
                strings.TrimPrefix(
                    strings.TrimSpace(m.Flag),
                    "--",
                ),
            )

            matched := false
            for _, t := range targets {
                if (t == fullName ||
                    t == baseName ||
                    t == groupName ||
                    t == flagName) {
                        matched = true
                        break
                }
            }

            if matched {
                filtered = append(filtered, m)
            }
        }

        if len(filtered) == 0 {
            fmt.Printf(
                "%s[!] %sNo module matched filter: %s%s%s\n\n",
                color.R, color.N, color.GG, moduleFilter, color.N,
            )
            return
        }

        modules = filtered
    }

    grouped := make(map[string][]ModInfoBlock)
    for _, m := range modules {
        group := extractModuleGroup(m.Name)
        grouped[group] = append(
            grouped[group],
            m,
        )
    }

    groups := make([]string, 0, len(grouped))
    for g := range grouped {
        groups = append(groups, g)
    }

    sort.Slice(
        groups, func(i, j int) bool {
            if groups[i] == "core" {
                return true
            }

            if groups[j] == "core" {
                return false
            }

            return groups[i] < groups[j]
        },
    )

    for _, group := range groups {
        mods := grouped[group]
        sort.Slice(
            mods, func(i, j int) bool {
                if mods[i].Flag != mods[j].Flag {
                    return mods[i].Flag < mods[j].Flag
                }

                return mods[i].Name < mods[j].Name
            },
        )

        fmt.Println(
            formatModHeader(
                group,
                example,
            ),
        )

        for _, m := range mods {
            if m.Args != "" {
                fmt.Printf(
                    "%s* %s%s %s%s%s\n",
                    color.DG, color.GG, m.Flag, color.CC, m.Args, color.N,
                )
            } else {
                fmt.Printf(
                    "%s* %s%s%s\n",
                    color.DG, color.GG, m.Flag, color.N,
                )
            }

            if showinfo && m.Desc != "" {
                sym := "└──"
                if example && len(m.Example) > 0 {
                    sym = "├──"
                }

                fmt.Printf(
                    "%s%s %s%s%s\n",
                    color.DG, sym, color.WW, m.Desc, color.N,
                )
            }

            if example && len(m.Example) > 0 {
                fmt.Printf(
                    "%s└── %sexample:%s\n",
                    color.DG, color.WW, color.N,
                )

                for _, ex := range m.Example {
                    if strings.HasPrefix(ex, "--") {
                        parts := strings.SplitN(ex, " ", 2)
                        if len(parts) == 2 {
                            fmt.Printf(
                                "   %s› %s%s %s%s%s\n",
                                color.DG, color.GG, parts[0],
                                color.CC, parts[1], color.N,
                            )
                            continue
                        }
                    }

                    fmt.Printf(
                        "   %s› %s%s%s\n",
                        color.DG, color.GG, ex, color.N,
                    )
                }
            }
        }

        fmt.Println()
    }
}

// Copyright (c) 2026 Senzdetta