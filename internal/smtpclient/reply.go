package smtpclient

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

type Reply struct {
	Code  int
	Lines []string
}

func (r Reply) String() string {
	return strings.Join(r.Lines, "\n")
}

func (r Reply) lastLine() string {
	if len(r.Lines) == 0 {
		return ""
	}

	return strings.TrimSpace(r.Lines[len(r.Lines)-1])
}

func (r Reply) check(command string, expected ...int) error {
	for _, code := range expected {
		if r.Code == code {
			return nil
		}
	}

	return &ReplyError{
		Command:  command,
		Reply:    r,
		Expected: expected,
	}
}

type ReplyError struct {
	Command  string
	Reply    Reply
	Expected []int
}

func (e *ReplyError) Error() string {
	return fmt.Sprintf(
		"smtp: %s: server replied %d %q, expected %v",
		e.Command,
		e.Reply.Code,
		e.Reply.lastLine(),
		e.Expected,
	)
}

func readReply(reader *bufio.Reader) (Reply, error) {
	var reply Reply

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return Reply{}, fmt.Errorf("smtp: read reply: %w", err)
		}

		line = strings.TrimRight(line, "\r\n")
		if len(line) < 3 {
			return Reply{}, fmt.Errorf("smtp: malformed reply line %q", line)
		}

		code, err := strconv.Atoi(line[:3])
		if err != nil {
			return Reply{}, fmt.Errorf("smtp: malformed reply code %q", line[:3])
		}

		reply.Code = code
		reply.Lines = append(reply.Lines, line)

		if len(line) == 3 || line[3] != '-' {
			return reply, nil
		}
	}
}
