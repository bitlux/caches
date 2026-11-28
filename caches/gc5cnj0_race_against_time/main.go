package main

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/bitlux/caches/lib/util"
)

const (
	URL = "https://www.fizzymagic.net/Geocaching/Info/RaceAgainstTime.php?Entry="
)

// guessChar returns the ASCII char of the best guess for the index'th byte of
// guess.
func guessChar(guess []byte, index int) byte {
	var currentGuess byte = '!'
	var longestTime time.Duration

	for g := range 16 {
		guess[index] = fmt.Sprintf("%X", g)[0]
		url := URL + string(guess)

		start := time.Now()
		// Get returns as soon as there is a response. You must read the entire
		// body to see how long the page takes to respond.
		res, err := http.Get(url)
		util.Must(err)
		_, err = io.ReadAll(res.Body)
		util.Must(err)
		util.Must(res.Body.Close())
		since := time.Since(start)

		fmt.Printf("%s: %s\n", string(guess), since)

		if since > longestTime {
			longestTime = since
			currentGuess = guess[index]
		}
	}

	fmt.Printf("guessing position %d is %c\n", index, currentGuess)
	return currentGuess
}

func main() {
	// Prime the pump, otherwise the first http.Get is unusually slow.
	_, err := http.Get(URL)
	util.Must(err)

	guess := []byte("0000000000000000")
	for i := range 16 {
		guess[i] = guessChar(guess, i)
	}
	fmt.Println(string(guess))
}
