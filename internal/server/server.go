package server

import (
	"fmt"
	"net"

	"github.com/bohdan-perekhrest/httpfromtcp/internal/response"
	"github.com/bohdan-perekhrest/httpfromtcp/internal/request"
)

type Handler func(w *response.Writer, req *request.Request)

type Server struct {
	port int
	closed bool
	handler Handler
}

func Serve(port int, handler Handler) (*Server, error) {
	s := &Server{
		port: port,
		closed: false,
		handler: handler,
	}

	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", s.port))
	if err != nil {

		return nil, nil
	}

	go s.listen(listener)
	return s, nil
}

func (s *Server) listen(listener net.Listener) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		if s.closed {
			return
		}

		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()

	req, err := request.RequestFromReader(conn)
	responseWriter := response.NewWriter(conn)
	if err != nil {
		responseWriter.WriteStatusLine( response.StatusBadRequest)
		responseWriter.WriteHeaders(response.GetDefaultHeaders(0))
		return
	}

	s.handler(responseWriter, req)
}

func (s *Server) Close() error {
	s.closed = true
	return nil
}
