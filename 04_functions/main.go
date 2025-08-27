package main

import "fmt"

func add(a, b int) int { return a + b }

func swap(a, b string) (string, string) { return b, a }

func main() {
	fmt.Println("add:", add(2, 3))
	x, y := swap("first", "second")
	fmt.Println("swap:", x, y)
}
