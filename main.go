package main

import (
	"fmt"

	"IntegralCalc/areas"
)

func main() {
	var opcao int

	fmt.Println("Qual area voce quer calcular?")
	fmt.Println("1 - Quadrado")
	fmt.Println("2 - Retangulo")
	fmt.Println("3 - Circulo")
	fmt.Print("Escolha de 1 a 3: ")
	fmt.Scanln(&opcao)

	switch opcao {
	case 1:
		var lado float64
		fmt.Print("Digite o lado do quadrado: ")
		fmt.Scanln(&lado)

		quadrado := areas.Quadrado{Lado: lado}
		fmt.Printf("Area do quadrado: %.2f\n", quadrado.Area())
	case 2:
		var base, altura float64
		fmt.Print("Digite a base do retangulo: ")
		fmt.Scanln(&base)
		fmt.Print("Digite a altura do retangulo: ")
		fmt.Scanln(&altura)

		retangulo := areas.Retangulo{Base: base, Altura: altura}
		fmt.Printf("Area do retangulo: %.2f\n", retangulo.Area())
	case 3:
		var raio float64
		fmt.Print("Digite o raio do circulo: ")
		fmt.Scanln(&raio)

		circulo := areas.Circulo{Raio: raio}
		fmt.Printf("Area do circulo: %.2f\n", circulo.Area())
	default:
		fmt.Println("Opcao invalida. Escolha entre 1 e 3.")
	}
}
