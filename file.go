package main 

import (
	"fmt"
	"os"
)

fun main() {
	data, err := os.ReadFile("boysnames.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return 
	}

	fmt.Println(string(data))
