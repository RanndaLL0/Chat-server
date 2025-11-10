package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

type Client struct {
	Name string
	Conn net.Conn
	Send chan string
}

type Hub struct {
	Clients   map[string]*Client
	Broadcast chan string
	Send      chan string
}

var (
	clients   = make(map[string]*Client)
	broadcast = make(chan string)
)

func handleBroadcast() {
	for msg := range broadcast {
		for _, client := range clients {
			client.Send <- msg
		}
	}
}

func handleOutgoing(c *Client) {
	for msg := range c.Send {
		fmt.Fprintln(c.Conn, msg)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	fmt.Fprint(conn, "Digite o seu nome: ")
	name, _ := bufio.NewReader(conn).ReadString('\n')
	name = strings.TrimSpace(name)

	client := &Client{Name: name, Conn: conn, Send: make(chan string)}
	clients[name] = client

	go handleOutgoing(client)

	fmt.Fprintf(conn, "Bem-vindo, %s!\n", name)

	scanner := bufio.NewScanner(conn)

	for scanner.Scan() {
		msg := scanner.Text()

		if strings.HasPrefix(msg, "/msg") {
			parts := strings.SplitN(msg, " ", 3)

			if len(parts) < 3 {
				client.Send <- "Uso: /msg <destino> <mensagem>"
				continue
			}

			to, text := parts[1], parts[2]

			if dest, ok := clients[to]; ok {
				dest.Send <- fmt.Sprintf("[Privado de %s] %s", client.Name, text)
			} else {
				client.Send <- fmt.Sprintf("Não foi encontrado o usuario %s", to)
			}

			continue

		} else if strings.HasPrefix(msg, "/changenick") {
			parts := strings.SplitN(msg, " ", 2)

			if len(parts) < 2 {
				fmt.Println("Uso: /changenick <novonick>")
			}
			oldName := client.Name
			clients[client.Name].Name = parts[1]
			client.Name = parts[1]

			broadcast <- fmt.Sprintf("Usuario [%s] agora é [%s]!", oldName, client.Name)

		} else if strings.HasPrefix(msg, "/exit") {

			fmt.Printf("Usuario %s saiu!", client.Name)
			close(client.Send)
			delete(clients, client.Name)
			conn.Close()

		} else {
			broadcast <- fmt.Sprintf("[%s] %s", client.Name, msg)
		}
	}

	delete(clients, client.Name)
}

func main() {

	listener, err := net.Listen("tcp", "localhost:3000")

	if err != nil {
		fmt.Println("erro ao estabeler conexão: ", err.Error())
	}
	defer listener.Close()

	go handleBroadcast()

	for {
		conn, _ := listener.Accept()
		go handleConnection(conn)
	}
}
