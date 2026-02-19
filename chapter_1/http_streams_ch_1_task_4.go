package chapter_1

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func GetLinesSync() {
	var reader, fileReadErr = os.Open("./chapter_1/messages.txt")

	str := ""

	if fileReadErr != nil {
		fmt.Println("Error:", fileReadErr.Error())
		return
	}

	for true {
		var buffer = make([]byte, 8)
		n, err := reader.Read(buffer)

		if err == io.EOF {
			fmt.Print("read: " + str + "\n")
			break
		}

		words := strings.Split(string(buffer[:n]), "\n")

		str += words[0]
		if len(words) > 1 {
			fmt.Print("read: " + str + "\n")
			str = ""
			str += words[len(words)-1]
		}
	}
}
