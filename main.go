package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("Digite seu nome: ")
	scanner.Scan()
	name := scanner.Text()

	fmt.Print("Digite sua idade: ")
	var age int
	fmt.Scan(&age)

	fmt.Println("==========================================")
	fmt.Println("Bem-vindo, a Calculadora de Integral.")
	fmt.Println()
	fmt.Println("Name: ", name)
	fmt.Println("Age: ", age)
	fmt.Println()
	fmt.Println("============================================")

}
