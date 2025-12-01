package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type LinkStatusModel struct {
	Links    map[string]string `json:"links"`
	LinksNum int               `json:"links_num"`
}

func main_point(w http.ResponseWriter, r *http.Request, srv *Server) {
	if r.Method == http.MethodPost {
		defer r.Body.Close()
		var decoded map[string]interface{}
		err := json.NewDecoder(r.Body).Decode(&decoded)
		if err != nil {
			log.Println("Error in decoding body")
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		val, ok := decoded["links"]
		if ok {
			if !srv.status {
				http.Error(w, "Service temporary unavailable", http.StatusServiceUnavailable)
				return
			}
			ls := check_links(val.([]interface{}), srv)
			add_links(srv, ls)
			model := LinkStatusModel{
				Links:    make(map[string]string),
				LinksNum: len(srv.lists) - 1,
			}
			for _, v := range ls {
				model.Links[v.url] = v.status
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(model); err != nil {
				log.Println("Error in encoding model")
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		} else {
			if !srv.status {
				http.Error(w, "Service temporary unavailable", http.StatusServiceUnavailable)
				return
			}
			buf := make_report(decoded["links_list"].([]interface{}), srv)
			headers := w.Header()
			headers.Set("Content-Type", "application/pdf")
			headers.Set("Content-Disposition", "attachment; filename=\"data.pdf\"")
			headers.Set("Content-Length", fmt.Sprintf("%d", len(buf)))
			headers.Set("Cache-Control", "no-cache, no-store, must-revalidate")
			headers.Set("Pragma", "no-cache")
			headers.Set("Expires", "0")
			w.Write(buf)
		}
	}
}
