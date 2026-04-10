# Lem-in

A digital ant farm simulator that finds the optimal path configuration for ants to move through a colony from start to end in the minimum number of turns.

## Overview

This program simulates ants moving through a colony of rooms connected by tunnels. All ants start in the `##start` room and must reach the `##end` room using the most efficient routing strategy.

**Key Insight:** The fastest solution isn't always a single shortest path—using multiple parallel paths simultaneously can significantly reduce total moves.

## Core Concepts

### The Challenge

- All ants begin in the `##start` room
- All ants must reach the `##end` room
- Each room (except start/end) can hold **only one ant at a time**
- Each tunnel can only be used **once per turn**
- Goal: Minimize the total number of turns required

### The Solution Strategy

The program solves this as a **multi-path optimization problem**:
1. Find all possible paths from start to end
2. Identify non-overlapping path combinations
3. Calculate the optimal ant distribution across paths
4. Simulate movement turn by turn

---

## Algorithm & Implementation

### 1. Path Discovery (DFS-based)

**Function:** `GetPaths()` in `internals/funcs.go`

The algorithm uses **Depth-First Search (DFS)** to discover all possible paths:

```
- Start from each neighbor of the start room
- Recursively explore connected rooms
- Track visited rooms to avoid cycles
- When end room is reached, store the path
- Optimize by removing redundant paths (paths that contain other paths)
```

**Key optimizations:**
- Paths are stored without start and end rooms (added later as needed)
- Redundant paths are filtered out during discovery
- Uses `HasPrefixSlice()` to detect and remove subpaths

### 2. Path Combination Selection

**Function:** Main logic in `main.go`

The algorithm evaluates combinations of non-overlapping paths:

```
For each path as a starting point:
  1. Initialize combination with this path
  2. Track visited nodes in this combination
  3. For each remaining path:
     - Check if it shares any intermediate rooms
     - If no overlap, add to combination
  4. Calculate steps for this combination
  5. Keep track of the best combination
```

**Non-overlapping check:** Two paths can be used together only if they share no intermediate rooms (except start/end).

### 3. Ant Distribution Algorithm

**Function:** `CalcSteps()` in `internals/funcs.go`

Distributes ants across paths to minimize total turns:

```
Given: N ants, M paths of varying lengths

Step 1: Find the longest path length (maxLen)
Step 2: Calculate capacity difference (diff)
Step 3: Distribute ants:
  - If ants >= active capacity:
    steps = (ants - diff) / M + maxLen - 1
  - Otherwise, remove longest path and recalculate
Step 4: Sort paths by length (shortest first)
```

**Formula breakdown:**
- `active` = number of paths + length difference
- `steps` = base distribution + longest path - 1
- Extra ants add one more step if remainder exists

### 4. Movement Simulation

**Function:** `MakeOutput()` in `internals/funcs.go`

Simulates ant movement turn by turn:

```
Phase 1 - Assignment:
  For each ant, assign to path with minimum completion time
  completion_time = path_length + already_assigned_ants

Phase 2 - Simulation:
  Each turn:
    1. Move existing ants forward (back to front to avoid collisions)
    2. Launch new ants from start if space available
    3. Print all moves for this turn
    4. Remove ants that reached the end
  Repeat until all ants complete
```

**Collision avoidance:** Ants are processed from back to front to ensure no two ants occupy the same room.

---

## Data Structures

### Room
```go
type Room struct {
    Name  string   // Room identifier
    Corx  string   // X coordinate
    Cory  string   // Y coordinate
    Links []string // Connected rooms
}
```

### BestPath
```go
var BestPath struct {
    Steps int        // Minimum turns needed
    Paths [][]string // Optimal path combination
}
```

### antState (Movement Simulation)
```go
type antState struct {
    id  int  // Ant identifier
    pos int  // Current position in path
}
```

---

## Input Format

Files must contain:
1. **Number of ants** (first line, positive integer)
2. **Rooms:** `name x y` (unique name, x-coordinate, y-coordinate)
3. **Links:** `room1-room2` (tunnel connections)
4. **Special markers:**
   - `##start` before the starting room
   - `##end` before the ending room
5. **Comments:** Lines starting with `#` (ignored, except `##start` and `##end`)

**Example:**
```
4
##start
0 0 3
2 2 5
3 4 0
##end
1 8 3
0-2
2-3
3-1
```

**Validation rules:**
- Ants count must be ≥ 1
- Exactly one start and one end room
- No duplicate room names
- No self-linking rooms
- Links must reference existing rooms

---

## Output Format

The program outputs ant movements turn by turn:
```
L1-room1 L2-room2 L3-room3
L1-room2 L2-room3 L4-room1
...
```

**Format:**
- `L[ant_number]-[room_name]` for each move
- Moves in the same turn are space-separated
- One line per turn

**Example output:**
```
L1-2 L2-2 L3-2 L4-2
L1-3 L2-3 L3-3 L4-3
L1-1 L2-1 L3-1 L4-1
```

---

## Usage

```bash
# Run with filename (automatically looks in examples/ folder)
go run . example00.txt

# Or use full path
go run . examples/example00.txt

# Build binary
go build -o lem-in
./lem-in example01.txt

# Test with bad examples (should show errors)
go run . badexample00.txt
```

---

## Project Structure

```
.
├── examples/          # Test files (good and bad examples)
│   ├── example00.txt  # Basic test case
│   ├── example01.txt  # Multiple paths scenario
│   ├── badexample00.txt # Invalid input tests
│   └── ...
├── internals/
│   └── funcs.go      # Core algorithms
│                       - Path finding (DFS)
│                       - Path combination evaluation
│                       - Step calculation
│                       - Movement simulation
├── main.go           # Entry point
│                       - Input parsing
│                       - Validation
│                       - Graph construction
│                       - Best path selection
├── go.mod            # Go module definition
└── README.md         # This file
```

---

## Implementation Details

### File: `main.go`

**Responsibilities:**
- Command-line argument parsing
- File reading and preprocessing
- Input validation (ants, rooms, links)
- Graph construction (room map)
- Path finding orchestration
- Best path selection logic

**Key features:**
- Automatic `examples/` folder resolution
- Cross-platform path handling
- Comprehensive error messages
- Support for comments in input files

### File: `internals/funcs.go`

**Responsibilities:**
- Path discovery algorithms
- Path validation and filtering
- Step calculation mathematics
- Movement simulation engine

**Key functions:**
- `GetPaths()`: Recursive DFS path finder
- `CalcSteps()`: Optimal step calculation with ant distribution
- `MakeOutput()`: Turn-by-turn movement simulator
- `Contains()`: Duplicate/overlap detection
- `MatchInt()`: Combination uniqueness checker

---

## Error Handling

The program validates input and displays specific errors for:

| Error | Meaning |
|-------|---------|
| `ERROR: invalid input` | Wrong number of command-line arguments |
| `ERROR: no such file with [name] name` | File not found |
| `ERROR: invalid amount of ants` | Ants count < 1 or not a number |
| `ERROR: invalid start room` | Start room format incorrect |
| `ERROR: invalid end room` | End room format incorrect |
| `ERROR: no start or end room` | Missing `##start` or `##end` |
| `ERROR: invalid link data` | Duplicate rooms, self-link, or non-existent room |
| `ERROR: not any possible way` | No path exists from start to end |
| `ERROR: Invalid data in file` | Unrecognized line format |

---

## Algorithm Complexity

### Time Complexity
- **Path Discovery:** O(V + E) where V = rooms, E = tunnels (DFS)
- **Combination Generation:** O(P²) where P = number of paths
- **Step Calculation:** O(P × log P) due to sorting
- **Movement Simulation:** O(T × A) where T = turns, A = ants

### Space Complexity
- **Graph Storage:** O(V + E)
- **Path Storage:** O(P × L) where L = average path length
- **Simulation State:** O(A)

---

## Performance Characteristics

**Optimal scenarios:**
- Single path: O(path_length + ants)
- Multiple non-overlapping paths: Divides work efficiently
- Balanced path lengths: Best ant distribution

**Edge cases:**
- All paths overlap: Falls back to shortest path
- More paths than ants: Uses only necessary paths
- Very long paths: May remove from consideration

---

## Requirements

- **Go:** 1.20 or higher
- **Dependencies:** Standard library only (no external packages)
- **OS:** Cross-platform (Windows, Linux, macOS)

---

## Examples & Testing

The `examples/` folder contains various test cases:

**Valid examples:**
- `example00.txt` - Simple 4-room colony
- `example01.txt` - Multiple path scenarios
- `example02.txt` - Complex network
- `example03-07.txt` - Edge cases and large colonies

**Invalid examples:**
- `badexample00.txt` - Invalid format tests
- `badexample01.txt` - Logic error tests

Run all examples to verify implementation:
```bash
for file in examples/example*.txt; do
    echo "Testing $file"
    go run . "$file"
    echo "---"
done
```

---

## Contributing & Extending

**Potential improvements:**
- Parallel path discovery using goroutines
- Visualization of ant movements
- Performance benchmarking tools
- Additional optimization algorithms (A*, Dijkstra variants)
- Support for weighted paths/rooms

---

## License

This is an educational project demonstrating graph algorithms and optimization techniques.
