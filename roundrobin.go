package main

import (
	"fmt"
	"os"
)

type Pair struct {
	A string
	B string
}

// generateRounds returns rounds of unique pairings in a round-robin style
func generateRounds(names []string) []struct {
	RoundPairs []Pair
	Sitter     string
} {
	n := len(names)
	isOdd := n%2 != 0
	var players []string
	players = append(players, names...)
	if isOdd {
		players = append(players, "BYE") // Add dummy to make even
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
	names := os.Args[1:]
	if len(names) < 2 {
		fmt.Println("Usage: go run roundrobin.go Name1 Name2 Name3 ...")
		return
	}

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

