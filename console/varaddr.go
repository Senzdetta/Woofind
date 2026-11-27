// https://github.com/Senzdetta/Woofind

package console

import (
    "os"
    "github.com/Senzdetta/Woofind/module/varaddr"
    "github.com/Senzdetta/Woofind/utils/invinput"
)

type Varaddr struct{}
func (c Varaddr) Execute(args []string) {
    if len(args) < 3 {
        invinput.MissingArgument()
        os.Exit(1)
    }

    varName := args[2]
    shiftAddr := ""

    for i := 3; i < len(args); i++ {
        switch args[i] {
            case "--shiftaddr":
                if i+1 < len(args) {
                    shiftAddr = args[i+1]
                    i++
                }
        }
    }

    varaddr.Execute(
        varName,
        shiftAddr,
    )
}

// Copyright (c) 2026 Senzdetta