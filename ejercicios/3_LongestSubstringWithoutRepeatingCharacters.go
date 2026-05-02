package ejercicios

import (
	"fmt"
)

func LongestSubstringWithoutRepeatingCharactersExec() {
	fmt.Printf("input: abcabcbb, expected: 3, output: %d", lengthOfLongestSubstring("abcabcbb"))
	fmt.Printf("\ninput: bbbbb, expected: 1, output: %d", lengthOfLongestSubstring("bbbbb"))
	fmt.Printf("\ninput: pwwkew, expected: 3, output: %d", lengthOfLongestSubstring("pwwkew"))
	fmt.Printf("\ninput: , expected: 0, output: %d", lengthOfLongestSubstring(""))
	fmt.Printf("\ninput: au, expected: 2, output: %d", lengthOfLongestSubstring("au"))
	fmt.Printf("\ninput: dvdf, expected: 3, output: %d", lengthOfLongestSubstring("dvdf"))
}

func lengthOfLongestSubstring(s string) int {

	if len(s) == 0 {
		return 0
	}

	start := 0
	longest := 0

	m := make(map[byte]int)

	for i := 0; i < len(s); i++ {
		c := s[i]

		// Si el caracter ya se encuentra en el hashmap
		if prev_idx, ok := m[c]; ok {
			// Está dentro de mi ventana actual, movemos el inicio de la ventana
			if prev_idx >= start {
				start = prev_idx + 1
			}
		}

		// Actualiza el ultimo index donde se vió "c", si no está lo crea
		m[c] = i

		// Si la longitud de la ventana actual es mayor "longest"
		if i-start+1 > longest {
			longest = i - start + 1
		}
	}
	return longest
}
