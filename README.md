# Pokedex CLI

A command-line interface application for exploring Pokemon locations and creatures using the [PokeAPI](https://pokeapi.co/). Built with Go as part of Boot.dev's Go programming course.

## Features

- Interactive REPL (Read-Eval-Print Loop) interface
- Browse Pokemon location areas with pagination
- Explore Pokemon found in specific locations
- Intelligent caching system with TTL expiration
- Thread-safe concurrent operations
- Type-safe API client using Go generics

## Prerequisites

- Go 1.23.5 or higher

## Installation

Clone the repository and navigate to the project directory:

```bash
cd pokedex-project
```

Install dependencies:

```bash
go mod download
```

## Usage

### Run the application

You have three options:

**Option 1: Use the pre-built binary**
```bash
./pokedexcli
```

**Option 2: Run directly with Go**
```bash
go run main.go
```

**Option 3: Build and run**
```bash
go build -o pokedexcli
./pokedexcli
```

### Available Commands

Once the application is running, you'll see the `Pokedex >` prompt. The following commands are available:

| Command | Description |
|---------|-------------|
| `help` | Display all available commands and their descriptions |
| `map` | Show the next 20 Pokemon location areas (paginated forward) |
| `mapb` | Show the previous 20 Pokemon location areas (paginated backward) |
| `explore <area-name>` | List all Pokemon found in a specific location area |
| `catch <pokemon-name>` | Catch a Pokemon (coming soon) |
| `exit` | Close the application |

### Example Session

```
Pokedex > help
Available commands:
  help - Displays a help message
  map - Shows the next 20 locations
  mapb - Shows the previous 20 locations
  explore - Explore a location
  catch - Catch a Pokemon
  exit - Exit the Pokedex

Pokedex > map
canalave-city-area
eterna-city-area
pastoria-city-area
...

Pokedex > explore canalave-city-area
Found Pokemon:
  - tentacool
  - tentacruel
  - staryu
  - magikarp
  - gyarados
  - finneon
  - lumineon

Pokedex > exit
```

## Project Structure

```
pokedex-project/
├── main.go                          # Application entry point
├── go.mod                           # Go module definition
├── go.sum                           # Dependency checksums
├── pokedexcli                       # Compiled binary
└── repl/                            # REPL package
    ├── repl_class.go               # Core REPL logic
    ├── repl_utils.go               # Utility functions
    ├── repl_test.go                # REPL tests
    ├── shared/
    │   └── repl_instance.go        # Singleton REPL instance
    ├── types/
    │   └── types.go                # Type definitions
    └── internal/
        ├── pokeapi/                # PokeAPI integration
        │   ├── API/                # HTTP client
        │   ├── commands/           # Command implementations
        │   ├── types/              # API response types
        │   └── consts/             # Constants
        └── pokecache/              # Caching layer
            ├── cache.class.go      # Cache implementation
            └── tests/              # Cache tests
```

## Architecture

### REPL System
The application uses a singleton pattern for the REPL (Read-Eval-Print Loop) with thread-safe initialization. Commands are registered in a dynamic command registry that maps command names to callback functions.

### API Client
The PokeAPI client uses Go generics for type-safe HTTP requests and JSON unmarshaling. It integrates seamlessly with the caching layer to minimize API calls.

### Caching Layer
A thread-safe, mutex-protected cache with Time-To-Live (TTL) based expiration. A background goroutine continuously removes expired entries to keep the cache clean.

### Key Design Patterns
- **Singleton Pattern**: Thread-safe REPL instance using `sync.Once`
- **Go Generics**: Type-safe API client (`PokeGet[T]()`)
- **Command Registry**: Dynamic command dispatch via map callbacks
- **Thread-Safety**: Mutex-protected cache for concurrent access

## Testing

Run the test suite:

```bash
go test ./...
```

Run tests with verbose output:

```bash
go test -v ./...
```

## Dependencies

- `github.com/posener/complete/v2` - Shell completion library
- `github.com/posener/script` - Script execution utilities

## Development Status

### Completed Features
- Interactive REPL interface
- Location area browsing with pagination
- Pokemon exploration by location
- HTTP client with response caching
- Thread-safe cache with TTL expiration

### Upcoming Features
- Pokemon catching functionality
- Pokedex management
- Pokemon information display

## License

Educational project from Boot.dev's Go course.

## API Reference

This project uses the [PokeAPI](https://pokeapi.co/), a free RESTful Pokemon API.
