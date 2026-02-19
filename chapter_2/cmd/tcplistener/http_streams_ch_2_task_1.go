package tcplistener

import (
	"fmt"
	"io"
	"net"
	"strings"
)

func ReadFromTCPStream() {
	var tcpConn, tcpConnErr = net.Listen("tcp", ":42069")

	if tcpConnErr != nil {
		fmt.Println("Error:", tcpConnErr.Error())
		tcpConn.Close()
		return
	}

	for {
		conn, connErr := tcpConn.Accept()

		if connErr != nil {
			fmt.Print("Failed to accept connection: ", tcpConnErr.Error())
			conn.Close()
			tcpConn.Close()
		}

		fmt.Print("Accepting tcp packets from: ", tcpConn.Addr().String(), "\n")

		lines := getLinesChannel(conn)

		for str := range lines {
			fmt.Print(str)
		}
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
