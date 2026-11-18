package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"time"

	"github.com/bitlux/caches/lib/util"
)

func main() {
	for t := range time.Tick(55 * time.Second) {
		contents := util.Wget("https://thenorthstargc.com/geocaching/GC589N8/image.php")

		hashBytes := sha256.Sum256(contents)
		hash := hex.EncodeToString(hashBytes[:])[:20]

		util.Must(os.WriteFile(hash+".jpg", contents, 0600))

		fmt.Printf("%s %s\n", t.Format(time.TimeOnly), hash)
	}
}
