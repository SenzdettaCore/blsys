// https://github.com/SenzdettaCore/blsys

package help

import (
    "strings"
    "github.com/SenzdettaCore/blsys/utils/color"
)

func formatModHeader(group string, example bool) string {
    if !example {
        return (color.DG +
            "— " +
            color.N +
            "Module: " +
            color.GG +
            group +
            color.N)
    }

    cols := getTermWidth()
    moduleRunes := len([]rune(group))

    centerTextLen := (1 +
        len("Module: ") +
        moduleRunes + 1)

    innerBudget := cols - 2

    if innerBudget <= centerTextLen {
        return (color.DG +
            "[ " +
            color.WW +
            "Module: " +
            color.GG +
            group +
            color.DG +
            " ]" +
            color.N)
    }

    totalDash := innerBudget - centerTextLen
    leftDash := totalDash / 2
    rightDash := totalDash - leftDash

    var b strings.Builder

    b.WriteString(color.DG)
    b.WriteString("[")
    b.WriteString(strings.Repeat("─", leftDash))
    b.WriteString(" ")
    b.WriteString(color.WW)
    b.WriteString("Module: ")
    b.WriteString(color.GG)
    b.WriteString(group)
    b.WriteString(color.DG)
    b.WriteString(" ")
    b.WriteString(strings.Repeat("─", rightDash))
    b.WriteString("]")
    b.WriteString(color.N)

    return b.String()
}

// Copyright (c) 2026 Senzdetta