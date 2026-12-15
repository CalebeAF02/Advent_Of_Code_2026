package src

import (
	"fmt"
	"os"
	"strconv"
)

type Contagem struct {
	valor      int
	quantidade int
}

func Executar() {
	var dados = ler("dicas/dia1_dados.txt")
	verLista(dados)
	var tabelaFrequencia = frequencia(dados)
	fmt.Println("\nLista Original! >>>>>>>>>>>>>>>>>>>>>>>>>>>>>>")

	verTabelaDeFrequencia(tabelaFrequencia)

	if sort(tabelaFrequencia) {
		fmt.Println("\n\nLista Ordenada! <<<<<<<<<<<<<<<<<<<<<<<<<<<<<<")
		verTabelaDeFrequencia(tabelaFrequencia)
	}

	fmt.Println("\n\nResultado")
	fmt.Printf("\nResultado Max: <%d>\n\n", max(tabelaFrequencia))
	fmt.Printf("\nResultado Min: <%d>\n\n", min(tabelaFrequencia))

}

func verLista(lista []int) {

	for _, item := range lista {
		fmt.Print(item)
	}
}

func verTabelaDeFrequencia(lista []*Contagem) {

	for _, item := range lista {
		fmt.Printf("Valor: %d | Quantidade: %d\n", item.valor, item.quantidade)
	}
}

func ler(Caminho string) []int {

	conteudo, err := os.ReadFile(Caminho)

	if err != nil {
		return nil
	}

	var item string = ""
	var novaLista []int

	for _, c := range conteudo {
		if c == 13 {

		} else if c != 10 {
			item += string(c)
		} else {
			fmt.Print("Antes: <" + item + ">\n")
			intItem, _ := strconv.Atoi(item)
			fmt.Printf("Depois: <%d> \n", intItem)
			novaLista = append(novaLista, intItem)
			item = ""
		}
	}
	if item != "" {
		intItem, _ := strconv.Atoi(item)
		novaLista = append(novaLista, intItem)
	}

	return novaLista
}

func frequencia(lista []int) []*Contagem {

	listaContagem := []*Contagem{}

	for _, item := range lista {

		status, contagem := existe(item, listaContagem)
		if status {
			contagem.quantidade = contagem.quantidade + 1
		} else {
			listaContagem = append(listaContagem, &Contagem{valor: item, quantidade: 1})
		}
	}

	return listaContagem
}

func existe(x int, lista []*Contagem) (bool, *Contagem) {
	for _, i := range lista {
		if i.valor == x {
			return true, i
		}
	}
	return false, nil
}

func sort(original []*Contagem) bool {
	n := len(original)
	statusGeral := false

	for i := n; i > 1; i-- {
		statusNesta := false

		for f := 0; f < i-1; f++ {
			if original[f].quantidade > original[f+1].quantidade {
				original[f], original[f+1] = original[f+1], original[f]
				statusNesta = true
				statusGeral = true
			}
		}

		if !statusNesta {
			break
		}
	}

	return statusGeral
}

func max(ordenado []*Contagem) int {
	fmt.Println("\n### Resultado Max ###")

	n := len(ordenado)

	fmt.Printf("\n V1: Valor(%d) | Quantidade(%d)", ordenado[n-1].valor, ordenado[n-1].quantidade)
	v1 := ordenado[n-1].valor

	fmt.Printf("\n V2: Valor(%d) | Quantidade(%d)", ordenado[n-2].valor, ordenado[n-2].quantidade)
	v2 := ordenado[n-2].valor

	fmt.Printf("\n V3: Valor(%d) | Quantidade(%d)\n", ordenado[n-3].valor, ordenado[n-4].quantidade)
	v3 := ordenado[n-3].valor

	var resultado int

	resultado = v1

	fmt.Printf("\n V1(%d) * V2(%d)", v1, v2)
	resultado *= v2
	fmt.Printf(" = %d", resultado)

	fmt.Printf("\n V1*V2(%d) * V3(%d)", resultado, v3)
	resultado *= v3
	fmt.Printf(" = %d\n\n", resultado)

	valor := (v1 * v2 * v3)
	return valor
}

func min(ordenado []*Contagem) int {
	fmt.Println("### Resultado Min ###")

	fmt.Printf("\n V1: Valor(%d) | Quantidade(%d)", ordenado[0].valor, ordenado[0].quantidade)
	v1 := ordenado[0].valor

	fmt.Printf("\n V2: Valor(%d) | Quantidade(%d)", ordenado[1].valor, ordenado[1].quantidade)
	v2 := ordenado[1].valor

	fmt.Printf("\n V3: Valor(%d) | Quantidade(%d)\n", ordenado[2].valor, ordenado[2].quantidade)
	v3 := ordenado[2].valor

	var resultado int

	resultado = v1

	fmt.Printf("\n V1(%d) * V2(%d)", v1, v2)
	resultado *= v2
	fmt.Printf(" = %d", resultado)

	fmt.Printf("\n V1*V2(%d) * V3(%d)", resultado, v3)
	resultado *= v3
	fmt.Printf(" = %d\n\n", resultado)

	valor := (v1 * v2 * v3)
	return valor
}
