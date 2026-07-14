package main

import "fmt"

const tempEbulicaoK = 373
// C = K - 273
// C = (F - 32) * 5 / 9
// F = (C * 9 / 5) + 32

func main() {
	tempEbulicaoC := tempEbulicaoK - 273
	tempEbulicaoF := (tempEbulicaoC * 9 / 5) + 32
	fmt.Printf("Temperatura de ebulição da água em Kelvin: %v °K\nTemperatura de ebulição da água em Celsius: %v °C\nTemperatura de ebulição da água em Fahrenheit: %v °F\n", tempEbulicaoK, tempEbulicaoC, tempEbulicaoF)
}