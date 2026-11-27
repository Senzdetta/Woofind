// https://github.com/Senzdetta/Woofind

package varaddr

import (
    "fmt"
    "os"
    "strconv"
    "unsafe"
    "github.com/Senzdetta/Woofind/utils/color"
)

func MemoryAddress(varName string, shiftAddrStr string) {
    val, ok := os.LookupEnv(varName)
    if !ok || val == "" {
        fmt.Printf(
            "%s[!] %sEnvironment variable: %s%s %sis empty or unset!\n",
            color.R, color.N, color.GG, varName, color.N,
        )
        return
    }

    var shift int64 = 0
    if shiftAddrStr != "" {
        parsed, err := strconv.ParseInt(shiftAddrStr, 0, 64)
        if err != nil {
            fmt.Printf(
                "%s[!] %sInvalid shift value: %s%s%s\n",
                color.R, color.N, color.GG, shiftAddrStr, color.N,
            )
            return
        }
        shift = parsed
    }

    dataPtr := unsafe.StringData(val)
    origAddr := uintptr(unsafe.Pointer(dataPtr))

    shiftedPtr := unsafe.Add(unsafe.Pointer(dataPtr), shift)
    shiftedAddr := uintptr(shiftedPtr)
    varAddr := uintptr(unsafe.Pointer(&val))

    fmt.Printf(
        "%s%s%s: %s%s %s-> %svar%s:%s0x%x%s, %sdata%s:%s0x%x%s, %sshifted%s:%s0x%x%s\n",
        color.BB, varName, color.N,
        color.GG, val, color.DG,
        color.WW, color.DG, color.YY, varAddr, color.DG,
        color.WW, color.DG, color.CC, origAddr, color.DG,
        color.WW, color.DG, color.BB, shiftedAddr, color.N,
    )
}

// Copyright (c) 2026 Senzdetta