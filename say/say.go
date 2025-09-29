package say

import (
	"fmt"
)

func SayHi(h string) {
	fmt.Printf("Welcome, %s\n", h)
}

func SayBye(h string) {
	fmt.Printf("Bye bye %s", h)
}
