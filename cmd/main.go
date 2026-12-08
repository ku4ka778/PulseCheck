package main

import (
    "fmt"
    config "github.com/ku4ka778/PulseCheck/internal/config"
    test   "gihub.com/ku4ka778/PulseCheck/internal/config"
)

func main() {
    test.Test()
    fmt.Println(config.Load())
}
