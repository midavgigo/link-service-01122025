package server

import (
	"bytes"
	"net/http"

	"github.com/jung-kurt/gofpdf"
)

func check_links(raw_links []interface{}, srv *Server) []LinkStatus {
	if srv.status {
		var links []string
		for _, v := range raw_links {
			links = append(links, v.(string))
		}
		results := make(chan LinkStatus, len(links))
		for _, v := range links {
			go func() {
				resp, err := http.Get(v)
				if err != nil {
					results <- LinkStatus{
						url:    v,
						status: "not avaliable",
					}
					return
				}
				switch resp.StatusCode {
				case http.StatusOK:
					results <- LinkStatus{
						url:    v,
						status: "avaliable",
					}
				default:
					results <- LinkStatus{
						url:    v,
						status: "not avaliable",
					}
				}
			}()
		}
		ls := make([]LinkStatus, len(links))
		for i := range ls {
			ls[i] = <-results
		}
		return ls
	}
	return []LinkStatus{}
}

func make_report(raw_ids []interface{}, srv *Server) []byte {
	if srv.status {
		pdf := gofpdf.New("P", "mm", "A4", "")
		pdf.AddPage()
		pdf.Ln(10)
		for _, id := range raw_ids {
			i := int(id.(float64))
			if i < 0 || i >= len(srv.lists) {
				return []byte{}
			}
			links := srv.lists[i]
			for _, link := range links {
				pdf.SetFont("Arial", "U", 12)
				pdf.Write(10, link.url+" - "+link.status)
				pdf.Ln(12)
			}
		}
		var buf bytes.Buffer
		pdf.Output(&buf)
		return buf.Bytes()
	}
	return []byte{}
}
