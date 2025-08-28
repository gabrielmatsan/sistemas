package internal

import (
	"fmt"
	"sync"
)

type Node struct {
	Value       string
	Neighbors   []*Node
}

type Graph struct {
	Nodes map[string]*Node
	Mutex *sync.RWMutex
}

type SearchResult struct {
	Found bool
	Path  []string
}

func CreateSampleGraph() *Graph {
	graph := &Graph{Nodes: make(map[string]*Node)}

	nodeA := &Node{Value: "A", Neighbors: []*Node{}}
	nodeB := &Node{Value: "B", Neighbors: []*Node{}}
	nodeC := &Node{Value: "C", Neighbors: []*Node{}}
	nodeD := &Node{Value: "D", Neighbors: []*Node{}}
	nodeE := &Node{Value: "E", Neighbors: []*Node{}}
	nodeF := &Node{Value: "F", Neighbors: []*Node{}}
	nodeG := &Node{Value: "G", Neighbors: []*Node{}}
	nodeH := &Node{Value: "H", Neighbors: []*Node{}}

	nodeA.Neighbors = []*Node{nodeB, nodeC, nodeD}
	nodeB.Neighbors = []*Node{nodeA, nodeE, nodeF}
	nodeC.Neighbors = []*Node{nodeA}
	nodeD.Neighbors = []*Node{nodeA, nodeG, nodeH}
	nodeE.Neighbors = []*Node{nodeB}
	nodeF.Neighbors = []*Node{nodeB}
	nodeG.Neighbors = []*Node{nodeD}
	nodeH.Neighbors = []*Node{nodeD}

	graph.Nodes["A"] = nodeA
	graph.Nodes["B"] = nodeB
	graph.Nodes["C"] = nodeC
	graph.Nodes["D"] = nodeD
	graph.Nodes["E"] = nodeE
	graph.Nodes["F"] = nodeF
	graph.Nodes["G"] = nodeG
	graph.Nodes["H"] = nodeH

	return graph
}

func PrintSearchResult(result *SearchResult, from, to string) {
	if result.Found {
		fmt.Printf("Caminho encontrado de %s para %s: %v\n", from, to, result.Path)
	} else {
		fmt.Printf("Nenhum caminho encontrado de %s para %s\n", from, to)
	}
}
