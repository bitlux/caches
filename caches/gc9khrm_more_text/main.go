package main

import (
	"fmt"
	"strings"
)

func main() {
	nato := strings.NewReplacer(
		"a", "alfa",
		"b", "bravo",
		"c", "charlie",
		"d", "delta",
		"e", "echo",
		"f", "foxtrot",
		"g", "golf",
		"h", "hotel",
		"i", "india",
		"j", "juliett",
		"k", "kilo",
		"l", "lima",
		"m", "mike",
		"n", "november",
		"o", "oscar",
		"p", "papa",
		"q", "quebec",
		"r", "romeo",
		"s", "sierra",
		"t", "tango",
		"u", "uniform",
		"w", "whiskey",
		"v", "victor",
		"x", "xray",
		"y", "yankee",
		"z", "zulu",
	)

	lapd := strings.NewReplacer(
		"a", "adam",
		"b", "boy",
		"c", "charlie",
		"d", "david",
		"e", "edward",
		"f", "frank",
		"g", "george",
		"h", "henry",
		"i", "ida",
		"j", "john",
		"k", "king",
		"l", "lincoln",
		"m", "mary",
		"n", "nora",
		"o", "ocean",
		"p", "paul",
		"q", "queen",
		"r", "robert",
		"s", "sam",
		"t", "tom",
		"u", "union",
		"v", "victor",
		"w", "william",
		"x", "xray",
		"y", "young",
		"z", "zebra",
	)

	str := "thequickbrownfoxjumpsoverthelazydog"

	llnn := nato.Replace(nato.Replace(lapd.Replace(lapd.Replace(str))))
	lnln := nato.Replace(lapd.Replace(nato.Replace(lapd.Replace(str))))
	lnnl := lapd.Replace(nato.Replace(nato.Replace(lapd.Replace(str))))
	nlln := nato.Replace(lapd.Replace(lapd.Replace(nato.Replace(str))))
	nlnl := lapd.Replace(nato.Replace(lapd.Replace(nato.Replace(str))))
	nnll := lapd.Replace(lapd.Replace(nato.Replace(nato.Replace(str))))

	counts := map[int]rune{}

	for _, str := range []string{llnn, lnln, lnnl, nlln, nlnl, nnll} {
		for r := 'a'; r <= 'z'; r++ {
			counts[strings.Count(str, string(r))] = r
		}
	}

	for _, i := range []int{844, 2483, 3397, 1351, 877, 112, 1527, 1850, 513,
		31, 652, 2577, 1013, 79, 3012, 614} {
		fmt.Printf("%c", counts[i])
	}
}
