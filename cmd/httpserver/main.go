package main

import (
	"os"
	"log"
	"os/signal"
	"syscall"
	"fmt"
	"bytes"
	"html/template"
	"net/http"
	"errors"
	"strings"
	"io"
	"crypto/sha256"

	"github.com/bohdan-perekhrest/httpfromtcp/internal/server"
	"github.com/bohdan-perekhrest/httpfromtcp/internal/request"
	"github.com/bohdan-perekhrest/httpfromtcp/internal/response"
	"github.com/bohdan-perekhrest/httpfromtcp/internal/headers"
)

const port = 42069

func main() {
	server, err := server.Serve(port, func(w *response.Writer, r *request.Request) {
		h := response.GetDefaultHeaders(0)
		var tmpl *template.Template
		var err error
		if strings.HasPrefix(r.RequestLine.RequestTarget, "/httpbin/") {
			req := strings.TrimPrefix(r.RequestLine.RequestTarget, "/httpbin/")
			res, err := http.Get("https://httpbin.org/"+req)
			if err != nil {
				return
			}

			h.Delete("Content-Length")
			h.Set("Transfer-Encoding", "chunked")
			h.Replace("Content-Type", "text/plain")
			h.Set("Trailer", "X-Content-SHA256")
			h.Set("Trailer", "X-Content-Length")
			w.WriteStatusLine(200)
			w.WriteHeaders(h)

			var totalLength int
			var totalResponse = []byte{}

			buf := make([]byte, 1024)
			for {
				n, err := res.Body.Read(buf)
				totalLength += n
				totalResponse = append(totalResponse, buf[:n]...)
				if err != nil {
					if errors.Is(err, io.EOF) {
						if n != 0 {
							w.WriteChunkedBody(buf, n)
						}
						trailers := headers.NewHeaders()
						trailers.Set("X-Content-Length", fmt.Sprintf("%d", totalLength))
						trailers.Set("X-Content-SHA256", fmt.Sprintf("%x", sha256.Sum256(totalResponse)))
						w.WriteBody([]byte("0\r\n"))
						w.WriteHeaders(*trailers)
						w.WriteBody([]byte("\r\n"))
					}
					return
				}
				w.WriteChunkedBody(buf, n)
			}
		} else {
			switch r.RequestLine.RequestTarget {
			case  "/yourproblem":
				w.WriteStatusLine(400)
				tmpl, err = template.ParseFiles("templates/400.html")
				if err != nil {
					return
				}
			case "/myproblem":
				w.WriteStatusLine(500)
				tmpl, err = template.ParseFiles("templates/500.html")
				if err != nil {
					return
				}

			case "/video":
				f, _ := os.ReadFile("assets/vim.mp4")
				h.Replace("content-type", "video/mp4")
				h.Replace("content-length", fmt.Sprintf("%d", len(f)))
				w.WriteStatusLine(200)
				w.WriteHeaders(h)
				w.WriteBody(f)
				return

			default:
				w.WriteStatusLine(200)
				tmpl, err = template.ParseFiles("templates/200.html")
				if err != nil {
					return
				}
			}

			buf := bytes.NewBuffer([]byte{})
			tmpl.Execute(buf, nil)
			body := buf.Bytes()
			h.Replace("content-length", fmt.Sprintf("%d", len(body)))
			w.WriteHeaders(h)
			w.WriteBody(body)
		}
	})
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
