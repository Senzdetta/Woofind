// https://github.com/Senzdetta/Woofind

package invinput

import (
    "fmt"
    "strings"
    "github.com/Senzdetta/Woofind/utils/color"
    "github.com/Senzdetta/Woofind/utils/vcore"
)

func InvalidOption(input string) {
    fmt.Printf(
        "%s[!] %sInvalid option: %s%s%s\n",
        color.R, color.N, color.GG, input, color.N,
    )

    fmt.Printf(
        "%s[!] %sTry: %s%s --help%s\n",
        color.R, color.N, color.GG, strings.ToLower(vcore.Name), color.N,
    )
}

// Copyright (c) 2026 Senzdetta