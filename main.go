package main

import "fmt"

func main() {
	const USDToEUR float64 = 0.88
	const USDToRUB float64 = 77.5
	var EURToRUB = USDToRUB / USDToEUR
	fmt.Println(EURToRUB)
}
