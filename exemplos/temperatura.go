package main

import "fmt"

const ebulicaoF = 212

func main() {

	tempFF := 32.0
	tempFC := 0.0
	tempF := ebulicaoF
	tempC := (tempF - 32) * 5 / 9
	fmt.Printf("Temperatura de ebulição em Fahrenheit: %v °F | Temperatura de ebulição em Celsius: %v °C\n", tempF, tempC)
	fmt.Printf("Temperatura de fusão da água em Fahrenheit: %v °F | Temperatura de fusão da água em Celsius: %v °C\n", tempFF, tempFC)
}