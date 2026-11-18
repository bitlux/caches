package main

import (
	"fmt"
	"strings"

	"github.com/bitlux/caches/lib/cipher"
	"github.com/bitlux/caches/lib/util"
)

func main() {
	str := util.ReadLines("justText.txt")[0]

	rep := strings.NewReplacer(
		"adam", "a",
		"boy", "b",
		"charlie", "c",
		"david", "d",
		"edward", "e",
		"george", "g",
		"henry", "h",
		"ida", "i",
		"lincoln", "l",
		"mary", "m",
		"nora", "n",
		"ocean", "o",
		"peter", "p",
		"robert", "r",
		"sam", "s",
		"tom", "t",
		"union", "u",
		"victor", "v",
		"william", "w",
		"young", "y",
		"zebra", "z",
	)

	for range 7 {
		str = rep.Replace(str)
	}

	key := "alertyouareabo"
	fmt.Println(cipher.CBFOTPDecode(str, key))
}
