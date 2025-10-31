package main

import "fmt"

func main() {
	// ARITMETICOS
	soma := 1 + 2
	subtracao := 1 - 2
	divisao := 10 / 2
	multiplicacao := 10 * 5
	resto := 10 % 2
	fmt.Println(soma, subtracao, divisao, multiplicacao, resto)

	// Atribuição
	var var1 string = "String"
	var2 := "String 2"
	fmt.Println(var1, var2)

	// Operadores Relacionais
	fmt.Println(1 > 2)
	fmt.Println(1 >= 2)
	fmt.Println(1 == 2)
	fmt.Println(1 <= 2)
	fmt.Println(1 < 2)
	fmt.Println(1 != 2)

	// Lógicos
	verdadeiro, falso := true, false
	fmt.Println(verdadeiro && falso)
	fmt.Println(verdadeiro || falso)
	fmt.Println(!verdadeiro)
	fmt.Println(!falso)

	// Unários
	numero := 10
	numero++
	fmt.Println(numero)

	numero += 15
	fmt.Println(numero)

	numero--
	fmt.Println(numero)

	numero -= 15
	fmt.Println(numero)

	numero *= 3
	fmt.Println(numero)

	numero /= 10
	fmt.Println(numero)

	numero %= 10
	fmt.Println(numero)

	// Ternário
	// Não existe
}
