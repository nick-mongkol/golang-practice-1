package main

import (
	"fmt"
	"time"

	"github.com/nick-mongkol/golang-practice-1/pwgen"
	"github.com/nick-mongkol/golang-practice-1/say"
	"github.com/nick-mongkol/golang-practice-1/waktu"
)

type Users struct {
	id   uint16
	name string
	pw   *string
}

func main() {
	// var newPw string = ""
	pw := "bruh"
	user1 := Users{
		id:   1,
		name: "Jojon",
		pw:   &pw,
	}

	skrng := time.Now()
	// for {
	say.SayHi(user1.name)
	waktu.TellTime(user1.name, skrng)
	// fmt.Println(&user1.name)
	// fmt.Println(*user1.pw)
	var opt string
	fmt.Println("Do you want to generate a new pw?? :")
	fmt.Scan(&opt)
	if opt == "y" {
		// fmt.Print("test")
		newPw := pwgen.GeneratePw(user1.name)
		// if err != nil {
		// 	fmt.Println("error :", err)
		// 	return
		// }
		user1.pw = &newPw
	} else {
		say.SayBye(user1.name)
	}
	// }
}
