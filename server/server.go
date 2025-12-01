package server

import (
	"log"
	"net/http"
)

type LinkStatus struct {
	url    string
	status string
}

type Server struct {
	Srv    *http.Server
	status bool
	lists  [][]LinkStatus
}

func MakeServer() *Server {
	server := Server{
		status: true,
		Srv: &http.Server{
			Addr: ":8080",
		},
	}
	fs := http.FileServer(http.Dir("./frontend"))
	http.Handle("/", fs)
	http.HandleFunc("/links", func(w http.ResponseWriter, r *http.Request) {
		main_point(w, r, &server)
	})
	go func() {
		err := server.Srv.ListenAndServe()
		if err != nil {
			switch err {
			case http.ErrServerClosed:
				log.Println("Server was closed")
			default:
				log.Println("Error in server:", err)
			}
		}
	}()
	return &server
}

func StopService(srv *Server) {
	srv.status = false
	srv.lists = make([][]LinkStatus, 0)
}

func StartService(srv *Server) {
	srv.status = true
}

func add_links(srv *Server, links []LinkStatus) {
	if srv.status {
		srv.lists = append(srv.lists, links)
	}
}
