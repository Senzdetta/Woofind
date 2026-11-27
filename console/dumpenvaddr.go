// https://github.com/Senzdetta/Woofind

package console

import (
    "github.com/Senzdetta/Woofind/module/dumpenvaddr"
)

type Dumpenvaddr struct{}
func (c Dumpenvaddr) Execute(args []string) {
    shiftAddr := ""
    for i := 2; i < len(args); i++ {
        switch args[i] {
            case "--shiftaddr":
                if i+1 < len(args) {
                    shiftAddr = args[i+1]
                    i++
                }
        }
    }

    dumpenvaddr.Execute(shiftAddr)
}

// Copyright (c) 2026 Senzdetta