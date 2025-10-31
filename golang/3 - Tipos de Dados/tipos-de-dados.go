package main

import (
	"errors"
	"fmt"
)

func main() {
	// int8, int16, int32, int64
	// int, pega da maquina 32 ou 64
	// := inferencia tmb pega pela maquina
	var numero int16 = 100
	fmt.Println(numero)

	// uint, unsyned int
	var numero2 uint32 = 1000
	fmt.Println(numero2)

	// Alias
	//INT32 = rune
	var numero3 rune = 1234
	fmt.Println(numero3)

	// Alias
	//Byte = uint8
	var numero4 byte = 123
	fmt.Println(numero4)

	// float32, float64
	var numeroReal1 float32 = 123.45
	fmt.Println(numeroReal1)

	//Nao tem char
	var str string = "Texto"
	fmt.Println(str)

	//Sempre aspas duplas, se for aspas simples ele pega ASCII
	char := 'B'
	fmt.Println(char)

	var textoValorZero string
	fmt.Println(textoValorZero)

	var booleano1 bool = true
	fmt.Println(booleano1)

	var erro error
	fmt.Println(erro)

	var erroComValor error = errors.New("Erro Interno")
	fmt.Println(erroComValor)
}
