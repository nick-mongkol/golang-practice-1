package waktu

import (
	"fmt"
	"time"
)

func TellTime(h string, a time.Time) {
	fmt.Printf("Hey, %s. The time right now is %s\n", h, a)
}

func TellTimeElapsed(h string) {
	fmt.Println("test")
}
