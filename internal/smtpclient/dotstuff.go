package smtpclient

import "strings"

func DotStuff(message []byte) []byte {
	text := strings.ReplaceAll(string(message), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	text = strings.TrimRight(text, "\n")

	if text == "" {
		return []byte(".\r\n")
	}

	var builder strings.Builder

	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, ".") {
			builder.WriteString(".")
		}

		builder.WriteString(line)
		builder.WriteString("\r\n")
	}

	builder.WriteString(".\r\n")

	return []byte(builder.String())
}
