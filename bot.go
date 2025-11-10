package main

import (
	"fmt"
	"strings"
	"bufio"
	"net"
)

type Bot struct {
	Name string
	Conn net.Conn
	Send chan string
}

var clients {

}