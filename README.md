# Round Robin Tournament Generator

A simple Go utility that generates round-robin tournament pairings from a list of participants.

## Overview

This tool takes a list of names as command-line arguments and generates a complete round-robin tournament schedule where every participant plays against every other participant exactly once. The participants are randomly shuffled before generating the rounds to ensure fair starting positions.

## Features

- **Random Shuffling**: Participants are randomly ordered before generating rounds
- **Odd Number Handling**: Automatically handles odd numbers of participants by having one person sit out each round
- **Complete Round-Robin**: Ensures every participant plays against every other participant exactly once
- **Clear Output**: Easy-to-read tournament schedule with emojis for visual clarity

## Installation

### Prerequisites
- Go 1.21 or higher

### Build from Source
```bash
git clone git@github.com:cohesivejones/roundrobin.git
cd roundrobin
go build -o roundrobin roundrobin.go
```

## Usage

### Basic Usage
```bash
go run roundrobin.go Alice Bob Charlie David
```

### With Built Binary
```bash
./roundrobin Alice Bob Charlie David Eve
```

### Example Output
```
🔀 Randomized order: [Charlie Alice Eve Bob David]

🔄 Round 1:
  - Charlie 🤝 David
  - Alice 🤝 Bob
  🪑 Sitting out: Eve

🔄 Round 2:
  - Charlie 🤝 Bob
  - David 🤝 Eve
  🪑 Sitting out: Alice

🔄 Round 3:
  - Charlie 🤝 Eve
  - Bob 🤝 Alice
  🪑 Sitting out: David

🔄 Round 4:
  - Charlie 🤝 Alice
  - Eve 🤝 David
  🪑 Sitting out: Bob
```

## How It Works

1. **Input Validation**: Checks that at least 2 participants are provided
2. **Randomization**: Shuffles the participant list using the current timestamp as seed
3. **Round Generation**: Uses the standard round-robin algorithm:
   - If odd number of participants, adds a "BYE" placeholder
   - Generates `n-1` rounds (where `n` is the number of participants)
   - In each round, pairs participants and rotates positions
   - Handles the "BYE" by having that participant sit out

## Algorithm Details

The round-robin algorithm ensures:
- **Completeness**: Every participant plays every other participant exactly once
- **Efficiency**: Minimum number of rounds required (`n-1` for `n` participants)
- **Fairness**: Each participant sits out the same number of times (when applicable)

## Use Cases

Perfect for organizing:
- Sports tournaments (tennis, ping pong, chess, etc.)
- Gaming competitions
- Meeting rotations
- Team-building exercises
- Any scenario requiring fair, complete pairings

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is open source and available under the [MIT License](LICENSE).

## Technical Notes

- Written in Go 1.21
- Uses standard library only (no external dependencies)
- Single file implementation for simplicity
- Cross-platform compatible
