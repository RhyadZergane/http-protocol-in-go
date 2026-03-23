package chapter_2

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func SendUDPPackets() {
	var udpConn, udpConnErr = net.ResolveUDPAddr("udp", ":42069")

	if udpConnErr != nil {
		fmt.Println("Error resolving udp conn: ", udpConnErr.Error())
		return
	}

	var udpSender, udpSenderErr = net.DialUDP("udp", nil, udpConn)

	defer udpSender.Close()

	if udpSenderErr != nil {
		fmt.Println("Error preparing udp con: ", udpSenderErr.Error())
		udpSender.Close()
		return
	}

	var reader = bufio.NewReader(os.Stdin)

	if reader == nil {
		fmt.Println("Error Reading from console")
		udpSender.Close()
		return
	}

	for {
		fmt.Print("> ")
		var read, readErr = reader.ReadString('\n')

		if readErr != nil {
			fmt.Println("Error: ", readErr.Error())
		}
		udpSender.Write([]byte(read))
	}
}
