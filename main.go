package main

import (
	"fmt"
	"main/server"
)

func main() {
	srv := server.MakeServer()
Loop:
	for {
		fmt.Println("Chose command:\n1) Stop (stop link service)\n2) Start (start link service)\n3) Reboot (reboot link service)\n4) Terminate (terminate app)")
		var cmd string
		fmt.Scan(&cmd)
		switch cmd {
		case "Stop":
			server.StopService(srv)
		case "Start":
			server.StartService(srv)
		case "Reboot":
			server.StopService(srv)
			server.StartService(srv)
		case "Terminate":
			srv.Srv.Close()
			break Loop
		}
	}
}
