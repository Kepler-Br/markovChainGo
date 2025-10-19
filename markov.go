package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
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

var NoMoreTokens = errors.New("no more tokens found for %s")

func (d *Dictionary) predict(key DictionaryKey) (string, error) {
	dictValue := d.dict[key]

	if dictValue == nil {
		return "", NoMoreTokens
	}
	if len(dictValue) == 0 {
		return "", fmt.Errorf("no tokens found for prediction for token '%v'", key)
	}

	totalWeight := 0

	for _, it := range dictValue {
		totalWeight += it
	}

	// Weighted random
	rnd := rand.IntN(totalWeight)
	for token, freq := range dictValue {
		if rnd < freq {
			return token, nil
		}
		rnd -= freq
	}

	// Nothing found. Should never happen
	return "", fmt.Errorf("weighted random has failed(?) for token '%v'. Total values: %v", key, len(dictValue))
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
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
		}
	}()
	fmt.Println("Total dict size:", len(dict.dict))
	for j := 0; j < 10; j++ {
		predictedString := []string{"Игорь: "}
		for i := 0; i < 500; i++ {
			token := [1]string{predictedString[i]}
			if predicted, err := dict.predict(token); err == nil {
				predictedString = append(predictedString, predicted)
			} else {
				if errors.Is(err, NoMoreTokens) {
					break
				} else {
					panic(err)
				}
			}
		}

		for _, token := range predictedString {
			fmt.Print(token)
		}
		fmt.Println()
	}

}
