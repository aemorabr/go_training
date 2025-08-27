package main

import "fmt"

type Speaker interface {
    Speak() string
}

type Dog struct{ Name string }

func (d Dog) Speak() string { return d.Name + " says woof" }

func say(s Speaker) { fmt.Println(s.Speak()) }

func main() {
    d := Dog{Name: "Rex"}
    say(d)
}
