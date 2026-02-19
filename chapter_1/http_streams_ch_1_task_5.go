package chapter_1

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func ReadFileUsingGoroutine() {
	var reader, fileReadErr = os.Open("./chapter_1/messages.txt")

	if fileReadErr != nil {
		fmt.Println("Error:", fileReadErr.Error())
		return
	}

	lines := getLinesChannel(reader)

	for str := range lines {
		fmt.Print("read: ", str, "\n")
	}
}

func getLinesChannel(reader io.ReadCloser) <-chan string {
	ch := make(chan string)

	go readParallel(reader, ch)
	return ch
}

func readParallel(reader io.ReadCloser, ch chan string) {
	defer close(ch)
	defer reader.Close()
	str := ""
	for true {
		var buffer = make([]byte, 8)
		n, err := reader.Read(buffer)

		words := strings.Split(string(buffer[:n]), "\n")

		if err == io.EOF {
			break
		}

		str += words[0]
		if len(words) > 1 {
			ch <- str
			str = ""
			str += words[len(words)-1]
		}
	}
	ch <- str
}
