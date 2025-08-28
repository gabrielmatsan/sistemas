package internal

import "fmt"

func (g *Graph) dfsSequential(current *Node, target string, visited map[string]bool, path []string) *SearchResult {
	// marca o nó atual como visitado
	visited[current.Value] = true

	// todo mundo modificava aqui
	//path = append(path, current.Value)

	// Criar uma cópia do caminho para evitar modificações compartilhadas
	currentPath := make([]string, len(path))
	copy(currentPath, path)
	currentPath = append(currentPath, current.Value)

	//se chegou, success
	if current.Value == target {
		return &SearchResult{
			Found: true,
			Path:  currentPath,
		}
	}

	// explorar os vizinhos
	for _, neighbor := range current.Neighbors {
		//se o vizinho não foi visitado, chama a função recursiva para o vizinho
		if !visited[neighbor.Value] {
			fmt.Printf("  %s explorando vizinho: %s\n", current.Value, neighbor.Value)
			result := g.dfsSequential(neighbor, target, visited, currentPath)
			//se o vizinho encontrou o alvo, retorna o resultado
			if result.Found {
				return result
			}
		}
	}

	//Volta para o nó anterior
	fmt.Printf("Volta de %s\n", current.Value)
	visited[current.Value] = false

	return &SearchResult{
		Found: false,
		Path:  nil,
	}
}

func (g *Graph) DfsSequential(from, to string) *SearchResult {
	startNode, exists := g.Nodes[from]
	if !exists {
		return &SearchResult{
			Found: false,
			Path:  []string{},
		}
	}

	visited := make(map[string]bool)
	path := []string{}

	return g.dfsSequential(startNode, to, visited, path)
}
