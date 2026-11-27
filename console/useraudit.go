// https://github.com/Senzdetta/Woofind

package console

import (
    "os"
    "github.com/Senzdetta/Woofind/module/useraudit"
)

type Useraudit struct{}
func (c Useraudit) Execute(args []string) {
    passwdFile := "/etc/passwd"
    shadowFile := "/etc/shadow"

    if prefix := os.Getenv("PREFIX"); prefix != "" {
        passwdFile = prefix + "/etc/passwd"
        shadowFile = prefix + "/etc/shadow"
    }

    shellStr := ""

    for i := 2; i < len(args); i++ {
        switch args[i] {
            case "--passwd":
                if i+1 < len(args) {
                    passwdFile = args[i+1]
                    i++
                }
            case "--shadow":
                if i+1 < len(args) {
                    shadowFile = args[i+1]
                    i++
                }
            case "--shell":
                if i+1 < len(args) {
                    shellStr = args[i+1]
                    i++
                }
        }
    }

    useraudit.Execute(
        passwdFile,
        shadowFile,
        shellStr,
    )
}

// Copyright (c) 2026 Senzdetta