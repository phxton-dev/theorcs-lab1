/*Loads the Horace Mapp adjacency list and finds
paths between rooms with BFS and DFS.*/
package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

//Adj list; vertex ID -> neighbor IDs + names.
type Graph struct {
	neighbors map[int][]int
	names     map[int]string
}

/*<----------->*/
//load
/*<----------->*/

//read rows of (name, ID, "neighbor, IDs") into a Graph
func loadGraph(filePath string) (*Graph, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return nil, err
	}

	graph := &Graph{map[int][]int{}, map[int]string{}}
	for _, row := range rows[1:] { //skip header
		id, err := strconv.Atoi(row[1])
		if err != nil {
			return nil, err
		}
		graph.names[id] = row[0]
		//skip whitespace in neighbor list
		for _, field := range strings.Split(row[2], ",") {
			if field = strings.TrimSpace(field); field == "" {
				continue
			}
			neighbor, err := strconv.Atoi(field)
			if err != nil {
				return nil, err
			}
			graph.neighbors[id] = append(graph.neighbors[id],
				neighbor)
		}
	}
	return graph, nil
}

//return ID of the vertex with the given name
func (graph *Graph) find(name string) int {
	for id, vertexName := range graph.names {
		if vertexName == name {
			return id
		}
	}
	log.Fatalf("no vertex named %q", name)
	return -1
}

/*<----------->*/
//searches
/*<----------->*/

/*bfs explore evt in one level then go down repeat until end/empty
queue, return the first path found or nil if none*/
func (graph *Graph) bfs(start, end int) []int {
	//vertex -> vertex it was reached from
	parent := map[int]int{start: start}
	queue := []int{start}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if current == end {
			//walk parents back to start
			path := []int{end}
			for current != start {
				current = parent[current]
				path = append([]int{current}, path...)
			}
			return path
		}
		for _, neighbor := range graph.neighbors[current] {
			if _, seen := parent[neighbor]; !seen {
				parent[neighbor] = current
				queue = append(queue, neighbor)
			}
		}
	}
	return nil
}

/*dfs down each branch, backtrack upon dead end, return the first
path found or nil if none*/
func (graph *Graph) dfs(current, end int, visited map[int]bool) []int {
	if current == end {
		return []int{end}
	}
	visited[current] = true
	for _, neighbor := range graph.neighbors[current] {
		if visited[neighbor] {
			continue
		}
		//prepend current to the path found from neighbor
		if path := graph.dfs(neighbor, end, visited); path != nil {
			return append([]int{current}, path...)
		}
	}
	return nil
}

//eccentricity: bfs from evt vertex, track distances, return the
//longest one found (unreachable pairs skipped)
// func (graph *Graph) eccentricity() int {
// 	longest := 0
// 	for start := range graph.names {
// 		dist := map[int]int{start: 0}
// 		for queue := []int{start}; len(queue) > 0; queue = queue[1:] {
// 			for _, neighbor := range graph.neighbors[queue[0]] {
// 				if _, seen := dist[neighbor]; !seen {
// 					dist[neighbor] = dist[queue[0]] + 1
// 					longest = max(longest, dist[neighbor])
// 					queue = append(queue, neighbor)
// 				}
// 			}
// 		}
// 	}
// 	return longest
// }

/*<----------->*/
//main
/*<----------->*/

//print path w/ room name joined by arrows
func (graph *Graph) printPath(label string, path []int) {
	names := make([]string, len(path))
	for i, id := range path {
		names[i] = graph.names[id]
	}
	fmt.Printf("%s: %s\n", label, strings.Join(names, " -> "))
}

/*print BFS and DFS paths from Olshan Lobby to Recording
Studio Room 1 (104F A).*/
func main() {
	graph, err := loadGraph("Horace Mapp - Adjacency List.csv")
	if err != nil {
		log.Fatal(err)
	}
	start, end := graph.find("Olshan"), graph.find("104F A")
	graph.printPath("BFS", graph.bfs(start, end))
	graph.printPath("DFS", graph.dfs(start, end, map[int]bool{}))
	// fmt.Println("Eccentricity:", graph.eccentricity()) // 14
}