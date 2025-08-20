package main

import (
	"fmt"
)

func binarySearch(arr []int, target int) int {
	baixo, alto := 0, len(arr)-1
	for baixo <= alto {
		meio := (baixo + alto) / 2
		chute := arr[meio]

		fmt.Printf("Baixo: %d, Alto: %d, Meio: %d, Chute: %d\n", baixo, alto, meio, chute)

		if chute == target {
			fmt.Printf("Encontrado %d na posição %d\n", target, meio)
			return meio
		}

		if chute > target {
			alto = meio - 1
		} else {
			baixo = meio + 1
		}
	}
	fmt.Printf("%d não encontrado\n", target)
	return -1 // retorna -1 se não encontrar
}

func main() {
	arr := []int{1, 3, 5, 7, 9, 11, 13, 15}
	target := 7

	binarySearch(arr, target)
}