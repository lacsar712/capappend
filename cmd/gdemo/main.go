package main

import (
	"fmt"
	"example.com/capappend/internal/grow"
)

func main() { fmt.Println(grow.Extend([]int{1, 2}, 3)) }
