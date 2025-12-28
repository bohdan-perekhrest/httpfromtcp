package headers

import (
	"bytes"
	"fmt"
	"strings"
)

var crlf = []byte("\r\n")


func NewHeaders() *Headers {
	return &Headers{
		headers: map[string]string{},
	}
}

func isToken(str byte) bool {
	found := false
	if (str >= 'A' && str <= 'Z') || (str >= 'a' && str <= 'z') || (str >= '0' && str <= '9') {
		found = true
	}

	switch str {
	case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
		found = true
	}

	return found
}

type Headers struct {
	headers map[string]string
}

func (h *Headers) ForEach(bc func(k, v string)) {
	for k, v := range h.headers {
		bc(k, v)
	}
}

func (h *Headers) Get(key string) string {
	name := strings.ToLower(key)
	return h.headers[name]
}

func (h *Headers) Set(key, value string) {
	name := strings.ToLower(key)
	v, ok := h.headers[name]
	if ok {
		h.headers[name] = fmt.Sprintf("%s,%s", v, value)
	} else {
		h.headers[name] = value
	}
}

func (h *Headers) Replace(key, value string) {
	name := strings.ToLower(key)
	h.headers[name] = value
}

func (h *Headers) Delete(key string) {
	name := strings.ToLower(key)
	delete(h.headers, name)
}

func (h Headers) Parse(data []byte) (int, bool, error) {
	read := bytes.Index(data, crlf)
	done := false
	if read == -1 {
		return 0, done, nil
	}

	if read == 0 {
		done = true
		read += len(crlf)
		return	read, done, nil
	}

	parts := bytes.SplitN(data[:read], []byte(":"), 2)

	fieldName := parts[0]
	if bytes.HasSuffix(fieldName, []byte(" ")) {
		return 0, done, fmt.Errorf("Malformed header - field name(suffix)")
	}

	for _, str := range fieldName {
		if !isToken(str) {
			return 0, done, fmt.Errorf("Malformed header - field name(token)")
		}
	}

	fieldValue := string(bytes.Trim(parts[1], " "))
	h.Set(string(fieldName), fieldValue)

	read += len(crlf)
	return read, done, nil
}
