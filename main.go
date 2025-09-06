package main

import (
	"crypto/tls"
	"fmt"
	"net"
)

func main() {
	// fmt.Println(os.Getenv("SMTP_PASSWORD"))
	conn, err := net.Dial("tcp", "smtp.gmail.com:587")
	fmt.Println("Connection Established")

	if err != nil {
		fmt.Println(err)
		return
	}

	recieve(conn)

	send_recieve(conn, "EHLO localhost\r\n")

	send_recieve(conn, "STARTTLS\r\n")

	tls_client := tls.Client(conn, &tls.Config{ServerName: "smtp.gmail.com"})
	if err := tls_client.Handshake(); err != nil {
		fmt.Println(err)
		return
	}

	send_recieve(tls_client, "AUTH LOGIN\r\n")
	conn.Close()
}

func send_recieve(conn net.Conn, message string) {
	_, err := conn.Write([]byte(message))
	fmt.Println("C: ", message)
	if err != nil {
		fmt.Println(err)
		return
	}
	recieve(conn)
}

func recieve(conn net.Conn) {
	buf2 := make([]byte, 1024)
	_, err := conn.Read(buf2)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("S: ", string(buf2))
}
