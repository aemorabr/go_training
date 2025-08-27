package main

import "fmt"

type Person struct {
    Name string
    Age  int
}

func (p Person) Greet() string { return fmt.Sprintf("Hi, I'm %s and I'm %d", p.Name, p.Age) }

func main() {
    p := Person{Name: "Alice", Age: 30}
    fmt.Println(p.Greet())
}
