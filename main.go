package main

import (
	"fmt"
	"strings"
)

func main() {
	result := BabySharkLyrics()
	fmt.Println(result)
}

func BabySharkLyrics() string {
	p := []string{"Baby shark", "Mommy shark", "Daddy shark", "Grandma shark", "Grandpa shark", "Let's go hunt"}
	r := ""
	for _, v := range p {
		r += strings.Repeat(v+", doo doo doo doo doo doo\n", 3) + v + "!\n"
	}
	return r + "Run away,…\n"
}
