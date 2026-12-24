// Netrunner v1.0.0 (multipurpose socket tool) ~by 0xcd80
package main

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"

	"github.com/google/shlex"
)

func server(port int, eFlag bool, execo string) {
	fmt.Println("listening on [any] " + strconv.Itoa(port) + " ...")
	ln, err := net.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil {
		//handle err
	}
	conn, err := ln.Accept()
	fmt.Println(conn.RemoteAddr())
	if err != nil {
		//handle err
	}
	//handle data
	if eFlag {
		args, _ := shlex.Split(execo)
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Stdin = conn
		cmd.Stdout = conn
		cmd.Stderr = conn
		err := cmd.Run()
		go readSocket(conn)
		if err != nil {
			fmt.Println(err)
		}
	} else {
		go readSocket(conn)
		stdinAndSocketWrite(conn)
	}
}

func client(ip string, port int, eFlag bool, execo string) {
	conn, err := net.Dial("tcp", ip+":"+strconv.Itoa(port))
	if err != nil {
		//handle err
		fmt.Println("Connection refused.")
		return
	}
	//handle data
	if eFlag {
		args, _ := shlex.Split(execo)
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Stdin = conn
		cmd.Stdout = conn
		cmd.Stderr = conn
		err := cmd.Run()
		go readSocket(conn)
		if err != nil {
			fmt.Println(err)
		}
	} else {
		go readSocket(conn)
		stdinAndSocketWrite(conn)
	}
}

func readSocket(c net.Conn) {
	bufCRead := make([]byte, 1024)
	for {
		n, _ := c.Read(bufCRead)
		fmt.Print(string(bufCRead[:n]))
	}
}

func stdinAndSocketWrite(conn net.Conn) {
	bufStdinRead := make([]byte, 1024)
	for {
		n, _ := os.Stdin.Read(bufStdinRead)
		conn.Write(bufStdinRead[:n])
	}
}

func help() {
	fmt.Println("Netrunner v1.0.0 (multipurpose socket tool) ~by 0xcd80")
	fmt.Println("listen:  netrunner -l PORT [-e]")
	fmt.Println("connect: netrunner HOST PORT [-e]")
	fmt.Println("-l PORT      Listen for connections")
	fmt.Println("-e COMMAND   Execute commands")
}

func main() {

	if len(os.Args) < 3 {
		help()
		return
	}
	//handle args
	lFlag := false
	eFlag := false
	execo := ""
	var port int
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "-l" {
			port, _ = strconv.Atoi(args[i+1])
			lFlag = true
		}
		if arg == "-e" {
			execo = args[i+1]
			eFlag = true
		}
	}
	if lFlag {
		server(port, eFlag, execo)
	} else {
		ip := os.Args[1]
		port, _ := strconv.Atoi(os.Args[2])
		client(ip, port, eFlag, execo)
	}
}
