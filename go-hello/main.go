package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Hello, World!")
	fmt.Println("Сейчас:", time.Now().Format(time.RFC3339))
}
