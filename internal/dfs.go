// Versão usando wg.Go() do Go 1.25 (mais limpa)
package internal

import (
	"context"
	"fmt"
	"sync"
)

func (g *Graph) dfs(ctx context.Context, current *Node, target string, visited *sync.Map, path []string, resultCh chan<- *SearchResult, wg *sync.WaitGroup) {

	// WaitGroup: serve para esperar todas as goroutines terminarem
	defer wg.Done()

	// Se o contexto for cancelado, retorna
	select {
	case <-ctx.Done():
		return
	default:
	}

	// sync.Map: para evitar race conditions, se o nó já foi visitado, retorna
	if _, loaded := visited.LoadOrStore(current.Value, true); loaded {
		return
	}

	// Criar um novo caminho para esta goroutine para evitar condições de corrida
	currentPath := make([]string, len(path))
	copy(currentPath, path)
	currentPath = append(currentPath, current.Value)

	fmt.Printf("Explorando: %s (thread)\n", current.Value)

	// Se o alvo for encontrado, envia o resultado e cancela o contexto
	// para sinalizar todas as outras goroutines a pararem.
	if current.Value == target {
		// Só envia o resultado se o canal não estiver fechado.
		// Um envio não bloqueante com um select evita um possível panic
		// se outra goroutine já encontrou o alvo e fechou o canal.
		select {
		case resultCh <- &SearchResult{Found: true, Path: currentPath}:
			fmt.Printf("🎯 Alvo encontrado: %s\n", current.Value)
			return
		default:
			return // Outra goroutine já encontrou o resultado.
		}
	}

	// Explora os vizinhos em paralelo lançando novas goroutines.
	for _, neighbor := range current.Neighbors {
		wg.Add(1)
		go g.dfs(ctx, neighbor, target, visited, currentPath, resultCh, wg)
	}

	fmt.Printf("← Volta de %s (thread)\n", current.Value)
}

// Dfs inicializa e inicia a busca em profundidade concorrente.
func (g *Graph) Dfs(from, to string) *SearchResult {
	startNode, exists := g.Nodes[from]
	if !exists {
		return &SearchResult{Found: false}
	}

	var wg sync.WaitGroup
	// sync.Map: para evitar race conditions, se o nó já foi visitado, retorna
	var visited sync.Map

	// Canal com buffer de tamanho 1 para armazenar o resultado.
	// Isso evita que o remetente fique bloqueado se o receptor não estiver pronto.
	resultCh := make(chan *SearchResult, 1)

	// Contexto para cancelamento cooperativo.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	wg.Add(1)
	go g.dfs(ctx, startNode, to, &visited, []string{}, resultCh, &wg)

	// Uma goroutine para fechar o canal quando todas as goroutines DFS terminarem.
	// Isso é crucial para evitar que a goroutine principal fique bloqueada indefinidamente.
	go func() {
		wg.Wait()
		close(resultCh)
	}()

	// Aguarda um resultado ou a busca ser concluída (canal fechado).
	result, ok := <-resultCh
	if ok {
		// Um resultado foi recebido, cancela todas as outras goroutines.
		cancel()
		return result
	}

	// O canal foi fechado e nenhum resultado foi encontrado.
	return &SearchResult{Found: false, Path: []string{} }
}
