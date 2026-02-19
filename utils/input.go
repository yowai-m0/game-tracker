package utils

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
    "strings"
    "unicode"
)

var Reader = bufio.NewReader(os.Stdin)

func ReadString(prompt string) string {
    fmt.Print(prompt)
    s, _ := Reader.ReadString('\n')
    return strings.TrimSpace(s)
}

func ReadInt(prompt string) (int, bool) {
    s := ReadString(prompt)
    for _, ch := range s {
        if !unicode.IsDigit(ch) {
            return 0, false
        }
    }
    if s == "" {
        return 0, false
    }
    n, _ := strconv.Atoi(s)
    return n, true
}

func ReadFloat(prompt string) (float64, bool) {
    s := ReadString(prompt)
    for _, ch := range s {
        if !unicode.IsDigit(ch) && ch != '.' {
            return 0, false
        }
    }
    if s == "" {
        return 0, false
    }
    n, _ := strconv.ParseFloat(s, 64)
    return n, true
}