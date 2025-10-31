package main

import "fmt"

func diaDaSemana(numero int) string {
	switch numero {
	case 1:
		return "Domingo"
	case 2:
		return "Segunda"
	case 3:
		return "Terça"
	case 4:
		return "Quarta"
	case 5:
		return "Quinta"
	case 6:
		return "Sexta"
	case 7:
		return "Sabado"
	default:
		return "Inválido"
	}
}

func diaDaSemana2(numero int) string {
	switch {
	case numero == 1:
		return "Domingo"
	case numero == 2:
		return "Segunda"
	case numero == 3:
		return "Terça"
	case numero == 4:
		return "Quarta"
	case numero == 5:
		return "Quinta"
	case numero == 6:
		return "Sexta"
	case numero == 7:
		return "Sabado"
	default:
		return "Inválido"
	}
}

func diaDaSemana3(numero int) string {
	var dia string
	switch numero {
	case 1:
		dia = "Domingo"
	case 2:
		dia = "Segunda"
		fallthrough
	case 3:
		dia = "Terça"
	case 4:
		dia = "Quarta"
	case 5:
		dia = "Quinta"
	case 6:
		dia = "Sexta"
	case 7:
		dia = "Sabado"
	default:
		dia = "Inválido"
	}
	return dia
}

func main() {
	fmt.Println("Switch")

	dia := diaDaSemana(2)
	fmt.Println(dia)

	dia2 := diaDaSemana2(2)
	fmt.Println(dia2)

	dia3 := diaDaSemana3(2)
	fmt.Println(dia3)
}
