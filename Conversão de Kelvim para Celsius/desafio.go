package main

import "fmt"

const ebulicaoKelvin = 373.15

func main() {
	kelvin := ebulicaoKelvin
	celsius := kelvin - 273.15

	fmt.Printf("O ponto de ebulição de %g K em Celsius é de %g °C\n", kelvin, celsius)
}
