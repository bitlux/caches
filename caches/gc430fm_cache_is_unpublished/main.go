package main

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/bitlux/caches/lib/util"
)

const URL = "https://www.geocaching.com/geocache/GC3C"

var chars = []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "A",
	"B", "C", "D", "F", "G", "H", "J", "K", "M", "N", "P", "Q", "R", "T", "U",
	"V", "W", "X", "Y", "Z"}

func main() {
	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	for i := 14; i < 17; i++ {
		a := chars[i]
		fmt.Println(a)
		for _, b := range chars {
			for _, c := range chars {
				url := URL + a + b + c
				resp, err := client.Head(url)
				util.Must(err)
				if resp.StatusCode == http.StatusNotFound {
					continue
				}

				title := resp.Header.Values("Location")[0]
				if strings.Contains(title, "n37") {
					fmt.Println(title)
					return
				}
			}
		}
	}
}
