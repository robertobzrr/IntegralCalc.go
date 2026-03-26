package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Digite um valor: ")
	text, _ := reader.ReadString('\n')

	fmt.Println("Resposta:", text)
}
