package main

import (
	"fmt"
	"math/rand/v2"
	"os"
)

func TwoLetterTokenizer(input []rune) ([]string, error) {
	tokenSize := 6
	ret := make([]string, 0, 100)

	//if len(input)/tokenSize*tokenSize != len(input) {
	//	return nil, errors.New(fmt.Sprintf("input is not even: %v", len(input)))
	//}

	for i := 0; i < len(input)/tokenSize; i++ {
		slice := input[i*tokenSize : i*tokenSize+tokenSize]
		ret = append(ret, string(slice))
	}

	return ret, nil
}

type CompiledDictionaryKey [1]string

type CompiledDictionaryNode struct {
	token string
	value int
}

type CompiledDictionary struct {
	dict map[CompiledDictionaryKey][]CompiledDictionaryNode
}

// TODO: use pointers instead of values
type DictionaryNode map[string]int

type DictionaryKey [1]string

type Dictionary struct {
	dict map[DictionaryKey]DictionaryNode
}

func (d *Dictionary) add(key DictionaryKey, token string) {
	if value, ok := d.dict[key]; ok {
		if _, ok2 := value[token]; ok2 {
			value[token] += 1
		} else {
			value[token] = 1
		}
	} else {
		d.dict[key] = DictionaryNode{token: 1}
	}
}

func (d *Dictionary) print() {
	for k, v := range d.dict {
		fmt.Printf("%v: %v\n", k, v)
	}
}

func (d *Dictionary) compile() CompiledDictionary {
	compDict := make(map[CompiledDictionaryKey][]CompiledDictionaryNode)

	for token, tokenCountMap := range d.dict {
		for token2, count := range tokenCountMap {
			compiledToken := CompiledDictionaryKey(token)
			if compiledValue, ok := compDict[compiledToken]; ok {
				compiled := CompiledDictionaryNode{token2, count}
				compDict[compiledToken] = append(compiledValue, compiled)
			} else {
				compiled := CompiledDictionaryNode{token2, count}
				compDict[compiledToken] = []CompiledDictionaryNode{compiled}
			}
		}
	}

	//for _, values := range compDict {
	//	var sum int64 = 0
	//	for i := 0; i < len(values); i++ {
	//		values[i].value += sum
	//		if sum < 0 {
	//			fmt.Printf("Overflow!")
	//		}
	//		sum += values[i].value
	//	}
	//}

	return CompiledDictionary{compDict}
}

func (cd *CompiledDictionary) print() {
	for k, v := range cd.dict {
		fmt.Printf("%v: %v\n", k, v)
	}
}

func (cd *CompiledDictionary) predict(key CompiledDictionaryKey) string {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
		}
	}()
	value := cd.dict[key]

	totalWeight := 0
	for _, it := range value {
		totalWeight += it.value
	}

	if len(value) == 0 {
		// TODO: No continuation?
		return ""
	}

	rnd := rand.IntN(totalWeight)
	for i := 0; i < len(value); i++ {
		if rnd < value[i].value {
			return value[i].token
		}
		rnd -= value[i].value
	}

	// Nothing found. Should never happen
	return ""
}

func NewDictionary() *Dictionary {
	return &Dictionary{make(map[DictionaryKey]DictionaryNode)}
}

func (d *Dictionary) learn(tokens []string) {
	for i := 0; i < len(tokens)-2; i++ {
		key := [1]string{tokens[i]}
		value := tokens[i+1]

		d.add(key, value)
	}
}

func RunTelegramMarkov(messages []Message) {
	dict := NewDictionary()
	for _, message := range messages {
		tokenized, err := TwoLetterTokenizer([]rune(message.text))

		if err != nil {
			panic(err)
		}

		name := make([]string, 0, 1)
		name = append(name, fmt.Sprintf("%s: ", message.name))

		prepended := append(name, tokenized...)

		dict.learn(prepended)
	}

	compiled := dict.compile()
	fmt.Println("Total dict size:", len(compiled.dict))
	for j := 0; j < 10; j++ {
		predictedString := []string{"Игорь: "}
		for i := 0; i < 500; i++ {
			token := [1]string{predictedString[i]}
			predicted := compiled.predict(token)
			predictedString = append(predictedString, predicted)
		}

		for _, token := range predictedString {
			fmt.Print(token)
		}
		fmt.Println()
	}

}

func RunMarkov(path string) {
	content, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	tokenized, err := TwoLetterTokenizer([]rune(string(content)))

	if err != nil {
		panic(err)
	}

	//frequencies := map[string]int{}
	//for _, token := range tokenized {
	//	if _, ok := frequencies[token]; ok {
	//		frequencies[token] += 1
	//	} else {
	//		frequencies[token] = 1
	//	}
	//}
	//
	//for key, value := range frequencies {
	//	fmt.Printf("'%v': %v, ", key, value)
	//}

	dict := NewDictionary()
	dict.learn(tokenized)

	//dict.print()

	//fmt.Println()

	compiled := dict.compile()

	//compiled.print()

	fmt.Println("Total dict size:", len(compiled.dict))

	predictedString := []string{"Хотя н"}
	for i := 0; i < 500; i++ {
		token := [1]string{predictedString[i]}
		predicted := compiled.predict(token)
		predictedString = append(predictedString, predicted)
	}

	for _, token := range predictedString {
		fmt.Print(token)
	}
	fmt.Println()
}
