package main

import (
	"fmt"
	"strings"
)

var depth int

func trace(name string) func() {
	fmt.Println(strings.Repeat("  ", depth) + "-> " + name)
	depth++

	return func() {
		depth--
		fmt.Println(strings.Repeat("  ", depth) + "<- " + name)
	}
}

func fib(n int) int {
	defer trace(fmt.Sprintf("fib(%d)", n))()
	if n <= 1 {
		return n
	}
	return fib(n-1) + fib(n-2)
}

func copyBook(id int) (status string) {
	defer trace(fmt.Sprintf("copyBook(%d)", id))()
	defer func() {
		status = status + " (cleanup done)"
	}()

	fmt.Println("open source")
	defer fmt.Println("close source")

	if id <= 0 {
		return "invalid id"
	}

	fmt.Println("open target")
	defer fmt.Println("close target")

	return "copied"
}

func main() {
	fmt.Println("fib(3) =", fib(3))
	fmt.Println("status:", copyBook(7))
	fmt.Println("status:", copyBook(0))
}
