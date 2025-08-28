package main

import (
	"aula-fabio/internal/matriz"
	"fmt"
)

// import (
// 	"aula-fabio/internal"
// 	"fmt"
// 	"time"
// )

// func main() {
// 	graph := internal.CreateSampleGraph()

// 	fmt.Println("=== Busca em Profundidade (DFS) ===")
// 	fmt.Println()

// 	// Teste principal: E para H
// 	// tempo de exceucao
// 	start := time.Now()
// 	result := graph.Dfs("E", "H")
// 	elapsed := time.Since(start)
// 	internal.PrintSearchResult(result, "E", "H")
// 	fmt.Println("Tempo de execução em paralelo: ", elapsed)

// 	start = time.Now()
// 	result = graph.DfsSequential("E", "H")
// 	elapsed = time.Since(start)
// 	internal.PrintSearchResult(result, "E", "H")
// 	fmt.Println("Tempo de execução sequencial: ", elapsed)
// }

func main() {
	matrix := matriz.NewMatrix(3, 3)
	matrix.Set(0, 0, 1)
	matrix.Set(0, 1, 2)
	matrix.Set(0, 2, 3)
	matrix.Set(1, 0, 4)
	matrix.Set(1, 1, 5)
	matrix.Set(1, 2, 6)
	matrix.Set(2, 0, 7)
	matrix.Set(2, 1, 8)
	matrix.Set(2, 2, 9)

	matrix.Print()

	sum := matrix.SumLinesInParallel()
	fmt.Println("Soma das linhas: ", sum)
}
