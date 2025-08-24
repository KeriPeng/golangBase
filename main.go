package main

import (
	"fmt"

	"github.com/KeriPeng/golangBase/task1"
)

func main() {
	testOneInt := []int{1, 2, 3, 4, 5, 1, 2, 3, 4}
	result := task1.GetOneInt(testOneInt)
	fmt.Println(result)
}
