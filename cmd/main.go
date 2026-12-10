package main

import (
    "fmt"
    config "github.com/ku4ka778/PulseCheck/internal/config"
)

func main() {
    fmt.Println(config.Load())
}
