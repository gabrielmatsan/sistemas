package star

import "aula-fabio/internal"

type Coordinates struct {
	X int
	Y int
}

type NodeState struct {
	Coordinates *Coordinates // coordenadas do nó
	G           float64      // custo real do caminho até o nó
	H           float64      // heuristica do nó (distancia euclidiana)
	F           float64      // f = g + h, custo total do caminho até o nó
	Parent      *NodeState   // pai do nó
	Index       int          // para o heap
}

// fila de prioridade para o algoritmo A*
type PriorityQueue []*NodeState

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	// em caso de empate, prioridade é baseada no H (heuristica)
	if pq[i].F == pq[j].F {
		return pq[i].H < pq[j].H
	}

	return pq[i].F < pq[j].F
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].Index = i
	pq[j].Index = j
}

// adiciona um novo nó à fila de prioridade
func (pq *PriorityQueue) Push(x interface{}) {
	n := len(*pq)
	item := x.(*NodeState)
	item.Index = n
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.Index = -1
	*pq = old[0 : n-1]
	return item
}

type Graph struct {
	Nodes       map[string]*internal.Node
	Coordinates map[string]Coordinates
}

// NewGraph cria um novo grafo
func NewGraph() *Graph {
	return &Graph{
		Nodes:       make(map[string]*internal.Node),
		Coordinates: make(map[string]Coordinates),
	}
}
