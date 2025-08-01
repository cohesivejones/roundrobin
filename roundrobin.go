package main

import (
	"fmt"
	"math/rand"
	"os"
	"time"
)

type Pair struct {
	A string
	B string
}

func shuffle(names []string) []string {
	rand.Seed(time.Now().UnixNano())
	shuffled := make([]string, len(names))
	copy(shuffled, names)

	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})
	return shuffled
}

func generateRounds(names []string) []struct {
	RoundPairs []Pair
	Sitter     string
} {
	n := len(names)
	isOdd := n%2 != 0
	players := append([]string{}, names...) // Copy to avoid mutating original

	if isOdd {
		players = append(players, "BYE") // Make count even
	}

	numRounds := len(players) - 1
	var rounds []struct {
		RoundPairs []Pair
		Sitter     string
	}

	for r := 0; r < numRounds; r++ {
		var roundPairs []Pair
		var sitter string

		for i := 0; i < len(players)/2; i++ {
			a, b := players[i], players[len(players)-1-i]
			if a == "BYE" {
				sitter = b
			} else if b == "BYE" {
				sitter = a
			} else {
				roundPairs = append(roundPairs, Pair{a, b})
			}
		}

		rounds = append(rounds, struct {
			RoundPairs []Pair
			Sitter     string
		}{
			RoundPairs: roundPairs,
			Sitter:     sitter,
		})

		// Rotate players (except first one)
		players = append([]string{players[0]}, append(players[2:], players[1])...)
	}

	return rounds
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run roundrobin.go Name1 Name2 Name3 ...")
		return
	}

	names := shuffle(os.Args[1:])
	fmt.Printf("🔀 Randomized order: %v\n\n", names)

	rounds := generateRounds(names)
	for i, round := range rounds {
		fmt.Printf("🔄 Round %d:\n", i+1)
		for _, pair := range round.RoundPairs {
			fmt.Printf("  - %s 🤝 %s\n", pair.A, pair.B)
		}
		if round.Sitter != "" {
			fmt.Printf("  🪑 Sitting out: %s\n", round.Sitter)
		}
		fmt.Println()
	}
}

