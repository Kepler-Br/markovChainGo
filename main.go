package main

import "fmt"

func main() {
	//RunMarkov("resources/output.txt")
	jsonOut := RunJson("resources/history/result.json", "resources/output.txt")
	fmt.Println(len(jsonOut))
	RunTelegramMarkov(jsonOut)
	//WeightedRandom()
}
