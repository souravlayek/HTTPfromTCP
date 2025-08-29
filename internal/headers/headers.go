package headers

import (
	"fmt"
	"regexp"
	"strings"
)

type Headers map[string]string

func NewHeaders() Headers {
	return Headers{}
}

func isValidLabel(label string) bool {
	// backtick is \x60 to avoid quoting hassles
	var allowed = regexp.MustCompile(`^[A-Za-z0-9!#$%&'*+._^\\x60|~-]+$`)

	return allowed.MatchString(label)
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	str := string(data)
	endIdx := strings.Index(str, "\r\n")
	lastIndex := strings.LastIndex(str, "\r\n")
	if lastIndex != endIdx {
		return lastIndex, true, nil
	}
	if endIdx == 0 {
		return 2, true, nil
	}
	if endIdx == -1 {
		return 0, false, nil
	}

	str = strings.TrimSpace(str[:endIdx])
	headerParts := strings.Split(str, " ")
	if colonIdx := strings.Index(headerParts[0], ":"); colonIdx == -1 || colonIdx != (len(headerParts[0])-1) {
		return 0, false, fmt.Errorf("invalid header: %s", str)
	}
	label := strings.Replace(headerParts[0], ":", "", 1)

	value := strings.Join(headerParts[1:], " ")
	if !isValidLabel(label) {
		return 0, false, fmt.Errorf("invalid header label: %s", label)
	}
	if val, exist := h[strings.ToLower(label)]; exist {
		val += ", " + value
		value = val
	}
	h[strings.ToLower(label)] = value
	return endIdx + 2, false, nil
}
