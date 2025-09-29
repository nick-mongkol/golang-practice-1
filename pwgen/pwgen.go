package pwgen

import (
	"fmt"
	"math/rand"
)

var pwObjectList = [5]string{"Car", "Bike", "Komodo", "Train", "Wreck"}
var pwAdjList = [5]string{"Strong", "Kind", "Blobby", "Walawe", "mboh"}

// var randomNum = rand.New(rand.NewSource(100))
var angkaRand = rand.Intn(100)
var newGenPass string

func GeneratePw(h string) string {
	idx1 := rand.Intn(len(pwObjectList))
	idx2 := rand.Intn(len(pwAdjList))
	// fmt.Println(angkaRand)
	newGenPass = fmt.Sprintf("%s%s%d", pwAdjList[idx1], pwObjectList[idx2], angkaRand)
	// newGenPass = fmt.Printf("Okay %s, Your new pw is %s%s%d\n", h, pwAdjList[idx1], pwObjectList[idx2], angkaRand)
	fmt.Printf("Okay %s, Your new pw is %s\n", h, newGenPass)
	return newGenPass
}
