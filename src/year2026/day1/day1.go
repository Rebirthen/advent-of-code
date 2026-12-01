package main

import (
	"container/heap"
	"fmt"
	"log"
	"strconv"

	"github.com/Rebirthen/advent-of-code/src/year2026"
)

type Entry struct {
	ID, Count int
	index     int
}

type PriorityQueue []*Entry

func (pq PriorityQueue) Len() int { return len(pq) }
func (pq PriorityQueue) Less(i, j int) bool {
	if pq[i].Count == pq[j].Count {
		return pq[i].ID > pq[j].ID
	}
	return pq[i].Count < pq[j].Count
}
func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *PriorityQueue) Push(x any) {
	item := x.(*Entry)
	item.index = len(*pq)
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	last := old[len(old)-1]
	*pq = old[:len(old)-1]
	last.index = -1
	return last
}

func main() {
	lines, err := year2026.ReadLines("src/year2026/day1/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	counts := make(map[int]*Entry)
	pq := &PriorityQueue{}
	heap.Init(pq)

	for _, line := range lines {
		number, err := strconv.Atoi(line)
		if err != nil {
			log.Fatalf("invalid ID %q: %v", line, err)
		}

		if item, exists := counts[number]; exists {
			item.Count++
			heap.Fix(pq, item.index)
		} else {
			item := &Entry{ID: number, Count: 1}
			counts[number] = item
			heap.Push(pq, item)
		}
	}

	if pq.Len() < 3 {
		log.Fatalf("need at least 3 distinct IDs, got %d", pq.Len())
	}

	result := 1
	for i := 0; i < 3; i++ {
		top := heap.Pop(pq).(*Entry)
		fmt.Printf("Number: %d, Count: %d\n", top.ID, top.Count)
		result *= top.ID
	}

	fmt.Printf("Result: %d\n", result)
}
