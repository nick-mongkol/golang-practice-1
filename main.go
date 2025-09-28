package main

import (
	// "fmt"
	"time"

	"github.com/nick-mongkol/golang-practice-1/say"
	"github.com/nick-mongkol/golang-practice-1/waktu"
)

type Users struct {
	id   uint16
	name string
	pw   string
}

func main() {
	user1 := Users{
		id:   1,
		name: "Jojon",
		pw:   "ukdc123",
	}

	skrng := time.Now()
	// for {
	say.SayHi(user1.name)
	waktu.TellTime(user1.name, skrng)
	// }
}
