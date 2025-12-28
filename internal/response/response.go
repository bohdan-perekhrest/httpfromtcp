package response

import (
	"io"
	"fmt"

	"github.com/bohdan-perekhrest/httpfromtcp/internal/headers"
)

type StatusCode int

const (
	StatusOk                  StatusCode = 200
	StatusBadRequest 	        StatusCode = 400
	StatusInternalServerError StatusCode = 500
)

func GetDefaultHeaders(contentLen int) headers.Headers {
	h := headers.NewHeaders()

	h.Set("Content-Length", fmt.Sprintf("%d", contentLen))
	h.Set("Connection", "close")
	h.Set("Content-Type", "text/html")

	return *h
}

type Writer struct {
	writer io.Writer
}

func NewWriter(writer io.Writer) *Writer {
	return &Writer{writer: writer}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	msg := "HTTP/1.1"
	switch statusCode {
	case StatusOk:
		msg += fmt.Sprintf(" %d %s", StatusOk, "OK")
	case StatusBadRequest:
		msg += fmt.Sprintf(" %d %s", StatusBadRequest, "Bad Request")
	case StatusInternalServerError:
		msg += fmt.Sprintf(" %d %s", StatusInternalServerError, "Internal Server Error")
	default:
		msg += fmt.Sprintf(" %d %s", statusCode, "")
	}

	msg += "\r\n"
	w.writer.Write([]byte(msg))

	return nil
}

func (w *Writer) WriteHeaders(h headers.Headers) error {
	h.ForEach(func(k, v string) {
		w.writer.Write([]byte(fmt.Sprintf("%s: %s\r\n", k, v)))
	})

	w.writer.Write([]byte("\r\n"))

	return nil
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	n, err := w.writer.Write(p)
	return n, err
}

func (w *Writer) WriteChunkedBody(p []byte, n int) (int, error) {
	str := fmt.Sprintf("%x\r\n%s\r\n", n, p)
	n, err := w.writer.Write([]byte(str))
	return n, err
}

func (w *Writer) WriteChunkedBodyDone() (int, error) {
	n, err := w.writer.Write([]byte("0\r\n\r\n"))
	return n, err
}
