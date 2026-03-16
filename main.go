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

	fmt.Println("Bem-vindo, ", name)

}
