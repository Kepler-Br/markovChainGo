package main

import (
	"encoding/json"
	"os"
)

type TelegramHistory struct {
	Name     string            `json:"name"`
	Type     string            `json:"type"`
	Id       int64             `json:"id"`
	Messages []TelegramMessage `json:"messages"`
}

type TelegramMessage struct {
	Id               int         `json:"id"`
	Type             string      `json:"type"`
	Date             string      `json:"date"`
	DateUnixtime     string      `json:"date_unixtime"`
	From             string      `json:"from"`
	FromId           string      `json:"from_id"`
	ReplyToMessageId int         `json:"reply_to_message_id"`
	Text             interface{} `json:"text"`
}

type Message struct {
	name string
	text string
}

func RunJson(path string, out string) []Message {
	value, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	myVal := TelegramHistory{}
	err = json.Unmarshal(value, &myVal)
	if err != nil {
		panic(err)
	}

	//fd, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE, 0666)
	//defer fd.Close()
	//if err != nil {
	//	panic(err)
	//}

	//buffFd := bufio.NewWriter(fd)
	//defer buffFd.Flush()

	messages := make([]Message, 0, len(myVal.Messages))
	for _, message := range myVal.Messages {
		_, text := message.FromId, message.Text

		//if message.FromId != "user6678458798" {
		//	continue
		//}

		switch v := text.(type) {
		case string:
			if len(v) == 0 {
				continue
			}
			//fmt.Fprintf(buffFd, "%v\n", v)
			messages = append(messages, Message{name: message.From, text: v})
		default:
			//fmt.Println("FUCK!")
		}
	}

	return messages

	//fmt.Println(myVal)
}
