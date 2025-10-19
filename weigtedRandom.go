package main

import (
	"fmt"
	"math/rand/v2"
)

type Node struct {
	name   string
	weight int
}

func WeightedRand(nodes []Node) Node {
	totalWeight := 0
	for _, node := range nodes {
		totalWeight += node.weight
	}

	rnd := rand.IntN(totalWeight)
	for i := 0; i < len(nodes); i++ {
		if rnd < nodes[i].weight {
			return nodes[i]
		}
		rnd -= nodes[i].weight
	}

	return nodes[0]
}

func WeightedRandom() {
	nodes := []Node{
		{"Orange", 20},
		{"Apple", 50},
		{"Banana", 30},
	}

	occurencies := make(map[string]float32)

	tests := 10000000
	for i := 0; i < tests; i++ {
		chosen := WeightedRand(nodes)
		if _, ok := occurencies[chosen.name]; ok {
			occurencies[chosen.name] += 1
		} else {
			occurencies[chosen.name] = 1
		}
	}

	fmt.Println("Total tests:", tests)
	for k, v := range occurencies {
		fmt.Println(k, v/float32(tests)*100)
	}
}
