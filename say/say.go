package say

import (
	"fmt"
	"time"
)

func SayHi(h string) {
	fmt.Printf("Welcome, %s\n", h)
}

func SayBye(h string) {
	fmt.Printf("Bye bye %s", h)
}

func SayTime(h string) {
	saiki := time.Now()
	fmt.Printf("Hey, %s. The time right now is %s", h, saiki)
}
