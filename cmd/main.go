package main

import (
    "fmt"
    "myproject/pkg/utils"
)

func main() {
    testStrings := []string{"", "abc", "Привет", "Hello 👋"}

    for _, str := range testStrings {
        result := utils.CountBytes(str)
        fmt.Printf("CountBytes(%q) = %d\n", str, result)
    }
}
