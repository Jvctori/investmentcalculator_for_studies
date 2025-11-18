package main
import (
	"fmt"
	"math"
)

func main() {

	// const : declaração de uma constante
	// o Go infere automaticamente o tipo do dado
	// por conveção: em constantes não é necessário declarar o tipo
	const inflationRate = 2.5
	// Inicia uma variável sem um valor, para depois atribui-lo
	// É possível fazer com que o go infira sobre o tipo da variável
	// por exmp: investimentAmount := 1000
	// o Go irá inferir que é um int, sem a necessidade de previa declaração de tipo
	// por conveção, declarar o tipo de explicitamente da forma:
	// var invetimentAmount float64 = 100.0
	// .. é mais usado em declarações globais ou quando é necessário explicitamente definir o tipo
	// ... dentro de funções, o convencional: investimentAmount := 1000.0
	var investimentAmount float64
	var investimentRatio float64
	var years float64
	// fmt.println(futureValue): imprime 201123.61876718214 no terminal
	// fmt.Scan() coleta uma informação do usuário
	// fmt.Scan() apenas aceita uma palavra ou digítos.
	// precisa ser passado o ponteiro (&) da variável e não a variável diretamente
	// ou seja: o endereço de memória atribuido aquela variável
	fmt.Print("Digite o valor do investimento: ")
	fmt.Scan(&investimentAmount)

	fmt.Print("Digite a porcentagem esperada de retorno: ")
	fmt.Scan(&investimentRatio)

	fmt.Print("Digite a quantidade de anos: ")
	fmt.Scan(&years)
	// float64() funciona como função, e os demais tipos: que altera o tipo do dado
	// math.Pow() eleva um numero a potência
	futureValue := investimentAmount * math.Pow(1+investimentRatio/100, years)
	futureRealValue := futureValue / math.Pow(1+inflationRate/100, years)
	// Print padrão usando fmt.Println()
	// fmt.Println("valor futuro:", futureValue)
	// fmt.Println("valor futuro considerado com inflação:", futureRealValue)
	// fnt.Printf() é usado para exibir no terminal de forma formatada:
	// %v (placeholder) representa a variável, \n: quebra a linha
	// outros tipos de representações com % existem
	// consultar documentação std
	// fmt.Printf("Future value: %.2f\nFuture value (ajusted for inflation): %.2f\n", futureValue, futureRealValue)
	// o `` permite quebrar o texto da string, note que o espaço de linhas é considerado na saída
	// fmt.Printf(`Future Value: %.2f\n
	// Future Real value: %.2f\n`, futureValue, futureRealValue)
	// fmt.Sprintf() permite armazenar uma string formatada em uma variavel
	formattedFV := fmt.Sprintf("Future value: %.2f\n", futureValue)
	formattedRFV := fmt.Sprintf("Future real value: %.2f\n", futureRealValue)
	fmt.Print(formattedFV, formattedRFV)
	retard()
}

func retard() {
	fmt.Printf("Olá, tudo bem?\n")
}
