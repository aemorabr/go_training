package main

import (
    "errors"
    "fmt"
)

func mayFail(flag bool) error {
    if flag {
        return errors.New("something went wrong")
    }
    return nil
}

func main() {
    if err := mayFail(true); err != nil {
        fmt.Println("error:", err)
    }
}
