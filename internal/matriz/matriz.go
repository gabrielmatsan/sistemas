package matriz

import (
	"fmt"
	"sync"
)

type Matrix struct {
	lines   int
	columns int
	matrix  [][]int
}

func (m *Matrix) Print() {
	for i := 0; i < m.lines; i++ {
		for j := 0; j < m.columns; j++ {
			fmt.Printf("%d ", m.matrix[i][j])
		}
		fmt.Println()
	}
}

func NewMatrix(lines, columns int) *Matrix {
	matrix := make([][]int, lines)
	for i := range matrix {
		matrix[i] = make([]int, columns)
	}
	return &Matrix{
		lines:   lines,
		columns: columns,
		matrix:  matrix,
	}
}

func (m *Matrix) Get(line, column int) int {
	return m.matrix[line][column]
}

func (m *Matrix) Set(line, column, value int) {
	m.matrix[line][column] = value
}

func (m *Matrix) GetLines() int {
	return m.lines
}

func (m *Matrix) GetColumns() int {
	return m.columns
}

func (m *Matrix) GetMatrix() [][]int {
	return m.matrix
}

// somar linhas em paralelo e somar tudo no final
func (m *Matrix) SumLinesInParallel() int {
	wg := sync.WaitGroup{}

	ch := make(chan int, m.lines)

	totalSum := 0
	for i := 0; i < m.lines; i++ {
		wg.Add(1)
		go func(line int) {
			defer wg.Done()
			sum := 0
			for j := 0; j < m.columns; j++ {
				sum += m.matrix[line][j]
			}
			fmt.Println("Soma da linha", line, "é", sum)
			ch <- sum
		}(i)
	}

	wg.Wait()

	close(ch)

	for sum := range ch {
		totalSum += sum
	}

	return totalSum
}
