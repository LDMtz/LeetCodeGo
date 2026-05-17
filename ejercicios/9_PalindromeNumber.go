package ejercicios

import (
	"fmt"
	"strconv"
)

func IsPalindromeExec() {
	fmt.Print(isPalindrome(124421))
	fmt.Print(isPalindromeV2(121))
}

// Versión convirtiendo a string
func isPalindrome(x int) bool {
	s := strconv.Itoa(x)
	j := len(s) - 1
	for i := 0; i < len(s)/2; i++ {
		if string(s[i]) != string(s[j]) {
			return false
		}
		j--

	}
	return true
}

// Versión  reconstruye el número al revés (NO ES MIA)
func isPalindromeV2(x int) bool {

	num := x
	reversed := 0

	if num < 0 {
		return false
	}
	for num != 0 {
		reversed = 10*reversed + num%10
		num /= 10
	}
	return reversed == x

}
