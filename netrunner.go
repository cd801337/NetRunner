// Netrunner v1.1.0 (multipurpose socket tool) ~by 0xcd80
package main

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"

	"github.com/google/shlex"
)

func executeCmd(conn net.Conn, execo string) {
	args, _ := shlex.Split(execo)
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdin = conn
	cmd.Stdout = conn
	cmd.Stderr = conn
	err := cmd.Run()
	if err != nil {
		//handle err
	}
}

type UDPWriter struct {
	conn *net.UDPConn
	addr *net.UDPAddr
}

func (w UDPWriter) Write(p []byte) (n int, err error) {
	return w.conn.WriteToUDP(p, w.addr)
}

func serverUDP(port int, eFlag bool, execo string) {
	addr, err := net.ResolveUDPAddr("udp", ":"+strconv.Itoa(port))
	if err != nil {
		//handle err
	}
	fmt.Println("listening on " + strconv.Itoa(port) + " ...")
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		//handle err
	}
	buf := make([]byte, 1024)
	for {
		n, clientAddr, err := conn.ReadFromUDP(buf)
		if err != nil {
			//handle err
		}
		if eFlag {
			args, _ := shlex.Split(execo)
			cmd := exec.Command(args[0], args[1:]...)
			cmd.Stdin = conn
			cmd.Stdout = UDPWriter{conn, clientAddr} //
			cmd.Stderr = UDPWriter{conn, clientAddr} //
			err := cmd.Run()
			if err != nil {
				//handle err
			}
		} else {
			// Echoes
			fmt.Print(string(buf[:n]))
			go func() {
				for {
					n, _ = os.Stdin.Read(buf)
					_, err = conn.WriteToUDP(buf[:n], clientAddr)
				}
			}()
		}
	}
}

func server(port int, eFlag bool, execo string) {
	fmt.Println("listening on " + strconv.Itoa(port) + " ...")
	ln, err := net.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil {
		//handle err
	}
	conn, err := ln.Accept()
	fmt.Println("Connected from " + conn.RemoteAddr().String())
	if err != nil {
		//handle err
	}
	//handle data
	if eFlag {
		executeCmd(conn, execo)
		go readSocket(conn)
		if err != nil {
			fmt.Println(err)
		}
	} else {
		go readSocket(conn)
		stdinAndSocketWrite(conn)
	}
}

func client(iProto string, ip string, port int, eFlag bool, execo string) {
	conn, err := net.Dial(iProto, ip+":"+strconv.Itoa(port))
	if err != nil {
		//handle err
		fmt.Println("Connection refused.")
		return
	}
	//fmt.Println("Connected to " + conn.RemoteAddr().String())
	//handle data
	if eFlag {
		executeCmd(conn, execo)
		go readSocket(conn)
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
	fmt.Println("Netrunner v1.1.0 (multipurpose socket tool) ~by 0xcd80")
	fmt.Println("listen:  netrunner -l PORT [-e COMMAND] [-u]")
	fmt.Println("connect: netrunner HOST PORT [-e COMMAND] [-u]")
	fmt.Println("-l PORT      Listen for connections")
	fmt.Println("-e COMMAND   Execute commands")
	fmt.Println("-u           UDP")
}

func main() {

	if len(os.Args) < 3 {
		help()
		return
	}
	//handle args
	iProto := "tcp"
	lFlag := false
	eFlag := false
	uFlag := false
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
		if arg == "-u" {
			iProto = "udp"
			uFlag = true
		}
	}
	if lFlag && !uFlag {
		server(port, eFlag, execo)
	} else if lFlag && uFlag {
		serverUDP(port, eFlag, execo)
	} else {
		ip := os.Args[1]
		port, _ := strconv.Atoi(os.Args[2])
		client(iProto, ip, port, eFlag, execo)
	}
}
