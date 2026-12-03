package main

import (
	"fmt"

	"github.com/bitlux/caches/lib/cipher"
	"github.com/bitlux/caches/lib/data"
)

func digitsToLetters(digits []byte) []rune {
	if len(digits)%2 == 1 {
		digits = digits[:len(digits)-1]
	}

	buff := make([]rune, 0, len(digits)/2)
	for i := 0; i < len(digits); i += 2 {
		n := 10*digits[i] + digits[i+1]
		n %= 26
		buff = append(buff, cipher.A1Decode(int(n)))
	}
	return buff
}

func lettersToDigits(letters []rune) []byte {
	if len(letters)%2 == 1 {
		letters = letters[:len(letters)-1]
	}

	buff := make([]byte, 0, len(letters)/2)
	for i := 0; i < len(letters); i += 2 {
		diff := letters[i] - letters[i+1]
		if diff < 0 {
			diff = -1 * diff
		}
		buff = append(buff, byte(diff%10))
	}
	return buff
}

func main() {
	digits := data.TauDigits()

	for len(digits) > 15 {
		letters := digitsToLetters(digits)
		digits = lettersToDigits(letters)
	}
	fmt.Printf("%v\n", digits)
}
