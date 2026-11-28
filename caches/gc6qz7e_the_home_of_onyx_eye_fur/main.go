package main

import (
	"fmt"
	"slices"

	"github.com/bitlux/caches/lib/cipher"
	"github.com/bitlux/caches/lib/data"
)

var (
	alphabet = []rune{'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'k', 'l',
		'm', 'n', 'o', 'p', 'q', 'r', 's', 't', 'u', 'v', 'w', 'x', 'y', 'z'}
	ciphertext = []int{15, 44, 69, 36, 94, 4, 39, 55, 16, 45, 2, 62, 82, 48, 11,
		95, 65, 21, 78, 9, 36, 94, 72, 18, 64, 3, 82, 23, 51, 89, 15, 59, 49, 22, 78,
		14, 55, 24, 83, 37, 64, 5, 94, 12, 45, 54, 76, 25, 11, 48, 69, 95}
)

func decode(key string) string {
	table := map[int]rune{}
	for i, char := range key {
		for j := i * 25; j < (i+1)*25; j++ {
			index := cipher.A1Encode(char) - 1
			if index > 8 {
				index--
			}
			table[j+1] = alphabet[(index+j)%25]
		}
	}

	ret := ""
	for _, c := range ciphertext {
		ret = fmt.Sprintf("%s%c", ret, table[c])
	}
	return ret
}

func main() {
	var flws []string

	for word := range data.Large() {
		if len(word) == 4 {
			flws = append(flws, word)
		}
	}

	keyword := slices.MaxFunc(flws, func(a, b string) int {
		return data.BigramScore(decode(a)) - data.BigramScore(decode(b))
	})
	fmt.Println(decode(keyword))
}
