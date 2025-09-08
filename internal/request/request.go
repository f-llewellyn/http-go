package request

import (
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
)

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

var ERROR_BAD_START_LINE = fmt.Errorf("bad start line")
var SEPARATOR = "\r\n"

func parseRequestLine(b string) (*RequestLine, string, error) {
	idx := strings.Index(b, SEPARATOR)
	if idx == -1 {
		return nil, b, nil
	}

	startLine := b[:idx]
	restOfMsg := b[idx+len(SEPARATOR):]

	var lineParts = strings.Split(startLine, " ")
	log.Print(len(lineParts))
	if len(lineParts) != 3 {
		return nil, restOfMsg, ERROR_BAD_START_LINE
	}
	var httpVersion = strings.ReplaceAll(lineParts[2], "HTTP/", "")

	return &RequestLine{
			HttpVersion:   httpVersion,
			RequestTarget: lineParts[1],
			Method:        lineParts[0],
		},
		restOfMsg, nil

}

func RequestFromReader(reader io.Reader) (*Request, error) {
	reqStr, err := io.ReadAll(reader)
	if err != nil {
		return nil, errors.Join(
			fmt.Errorf("unable to io.ReadAll"),
			err,
		)
	}

	reqLine, _, err := parseRequestLine(string(reqStr))
	if err != nil {
		return nil, err
	}

	return &Request{RequestLine: *reqLine}, nil
}
