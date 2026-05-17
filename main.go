package main

import (
	"fmt"
	"os"

	e "leet-code-go/ejercicios"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Uso: go run main.go <ejercicio>")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "1_TwoSum":
		e.TwoSumExec()
	case "2_AddTwoNumbers":
		e.AddTwoNumbersExec()
	case "3_LongestSubstringWithoutRepeatingCharacters":
		e.LongestSubstringWithoutRepeatingCharactersExec()
	case "4_MedianOfTwoSortedArrays":
		e.MedianOfTwoSortedArraysExec()
	case "9_PalindromeNumber":
		e.IsPalindromeExec()
	default:
		fmt.Printf("Script '%s' no encontrado\n", os.Args[1])
		os.Exit(1)
	}
}
