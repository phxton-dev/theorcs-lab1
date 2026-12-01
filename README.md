# Horace Mann BFS / DFS

Finds a path between two rooms at Horace Mann using Breadth-First Search
and Depth-First Search on a hand-built map of the school.

- `Horace Mapp - Adjacency List.csv`: each row is a room name, its vertex
  ID, and the IDs of the rooms next to it.
- `main.go`: loads the CSV into a map of vertex ID to neighbor IDs, then
  runs BFS and DFS from Olshan Lobby to Recording Studio Room 1 (104F A).

## Run it

**Windows, no setup:** download `bfs-windows.zip` from Releases and unzip
it. Open a terminal in the unzipped folder and run:

```
.\bfs.exe
```

**From source** (needs [Go](https://go.dev/dl/)):

```
go build -o bfs.exe main.go
.\bfs.exe
```

Keep the CSV in the folder you run the program from.

## Output

BFS (shortest path, fewest rooms):

> Olshan -> Tibbett Ave -> Alumni Field -> Alumni N Edge -> Fisher Commons
> -> Elevator X -> Music Hall Entrance -> Music Hallway -> 104F -> 104F A

DFS (first path found by going deep, so it is much longer):

> Olshan -> Stair A(Olshan,basement) -> Hallway B.1 -> B05L -> Hallway B
> -> Staircase B -> 121L -> Halllway 1.1 -> Stairway(1,2)2 -> Hallway L22
> -> Boy's bathroom -> Hallway 2.3 -> Elevator -> Hallway B.3
> -> Girls Restroom B.4 -> Hallway B.4 -> Spence Cottage -> Red Brick Patio
> -> Hallway 2F (nurse) -> Hallway F2 -> Lunch Hallway -> Alumni E Edge
> -> Alumni Field -> Tibbett Ave -> Hallway 1.2 -> Stairway(1,2)1
> -> Hallway L21 -> Alumni N Edge -> Fisher Commons -> Elevator X
> -> Fisher Balcony (Hall) -> 410F -> Fisher Hallway -> Stair A Fisher
> -> Music Hallway -> 104F -> 104F A
