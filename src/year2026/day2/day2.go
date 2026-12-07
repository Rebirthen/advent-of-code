package main

import (
	"fmt"
	"log"
	"os"

	"github.com/Rebirthen/advent-of-code/src/year2026"
)

func main() {
	program := ""
	if len(os.Args) > 1 {
		program = os.Args[1]
	} else {
		lines, err := year2026.ReadLines("src/year2026/day2/input.txt")
		if err != nil {
			log.Fatal(err)
		}
		for _, line := range lines {
			program += line
		}
	}

	fmt.Println("Input:", program)

	fmt.Println("Result:", calculate2(program))
}

type node struct {
	value byte
	next  *node
}

func calculate(str string) int {
	waypoints := []byte{'r', 'o', 'y', 'g', 'b', 'v'}

	firstNode := &node{value: waypoints[0]}
	currentNode := firstNode
	for i := 1; i < len(waypoints); i++ {
		currentNode.next = &node{value: waypoints[i]}
		currentNode = currentNode.next
	}

	currentNode.next = firstNode

	currentWaypoint := firstNode.next
	distance := 0

	i := 0
	for len(str) > i {
		if str[i] == currentWaypoint.value {
			i++
		}
		currentWaypoint = currentWaypoint.next
		distance++
	}

	return distance
}

func calculate2(str string) int {
	waypoints := []byte{'r', 'o', 'y', 'g', 'b', 'v'}

	firstNode := &node{value: waypoints[0]}
	currentNode := firstNode
	for i := 1; i < len(waypoints); i++ {
		currentNode.next = &node{value: waypoints[i]}
		currentNode = currentNode.next
	}

	currentNode.next = firstNode

	currentWaypoint := firstNode.next
	distance := 0


	
	strMap := make(map[byte]int)

	for i:= 0; i < len(str); i++ {
		strMap[str[i]]++
	}

	index := 0

	fastest := []byte{'r', 'v', 'b', 'g', 'y', 'o'}

	for len(strMap) > 0  {
		if(strMap[fastest[index]] > 0) {
			if( currentWaypoint.value == fastest[index]) {
				strMap[fastest[index]]--
				if(strMap[fastest[index]] == 0) {
					delete(strMap, fastest[index])
					index++
				}
			}
		}else{
			index++;
		}

		currentWaypoint = currentWaypoint.next
		distance++
	}

	return distance
}



       

