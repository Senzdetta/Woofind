// https://github.com/Senzdetta/Woofind

package console

import (
    "os"
    "github.com/Senzdetta/Woofind/utils/invinput"
)

func Console(input string) {
    args := os.Args
    if len(args) < 2 {
        invinput.MissingArgument()
        os.Exit(1)
    }

    commands := map[string]Command{
        "--help": Help{},
        "--version": Version{},
        "--selfuninstall": Selfuninstall{},
        "--uwu": Uwu{},
        "--sysinfo": Sysinfo{},
        "--procinfo": Procinfo{},
        "--checkroot": Checkroot{},
        "--dumpstring": Dumpstring{},
        "--decode": Decode{},
        "--pattern-scan": Patternscan{},
        "--permission": Permission{},
        "--owner": Owner{},
        "--capability": Capability{},
        "--varaddr": Varaddr{},
        "--dumpenvaddr": Dumpenvaddr{},
        "--useraudit": Useraudit{},
        "--list": List{},
    }

    if cmd, ok := commands[args[1]]; ok {
        cmd.Execute(args)
    } else {
        invinput.InvalidOption(args[1])
        os.Exit(1)
    }
}

// Copyright (c) 2026 Senzdetta