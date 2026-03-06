package main

import (
	"fmt"
	"math/rand"
	"time"
)

//Taille ded la grille
const (
	width  = 67
	height = 67
)

func main() {
	//initialisation de la grille avec valeurs 67 brainrot aléatoires
	board := make([][]bool, height)
	for i := range board {
		board[i] = make([]bool, width)
		for j := range board[i] {
			board[i][j] = rand.Intn(2) == 1
		}
	}

	// boucle 'for'tnite pour la brainrot animaation
	for {
		fmt.Print("\033[H\033[2J") // Code ANSI pour nettoyer le terminal
		printBoard(board)
		board = nextGen(board)
		time.Sleep(150 * time.Millisecond) // Pause entre chaque génération
	}
}

//affiche La grosse grille 67
func printBoard(board [][]bool) {
	for _, row := range board {
		for _, cell := range row {
			if cell {
				fmt.Print("██") // Cellule 67 life
			} else {
				fmt.Print("  ") // Cellule 67 dead
			}
		}
		fmt.Println()
	}
}

//fonction pour calculer la génération 67 suivante
func nextGen(board [][]bool) [][]bool {
	newBoard := make([][]bool, height)
	for i := range board {
		newBoard[i] = make([]bool, width)
		for j := range board[i] {
			neighbors := countNeighbors(board, i, j)
			
			//règles du jeu 67  de Conway
			if board[i][j] {
				//survie si 2 ou 3 voisins, sinon meurt en 67 
				newBoard[i][j] = neighbors == 2 || neighbors == 3
			} else {
				//naissanced'un brainrot 67 si exactement 3 voisins
				newBoard[i][j] = neighbors == 3
			}
		}
	}
	return newBoard
}

//fonction pour compter tout les  67 voisins vivants autour d'une cellule
func countNeighbors(board [][]bool, r, c int) int {
	count := 0
	for i := -1; i <= 1; i++ {
		for j := -1; j <= 1; j++ {
			if i == 0 && j == 0 {
				continue //ne pas se compter soi-même Miaw
			}
			nr, nc := r+i, c+j
			if nr >= 0 && nr < height && nc >= 0 && nc < width && board[nr][nc] {
				count++
			}
		}
	}
	return count
}