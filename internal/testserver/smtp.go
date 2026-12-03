package testserver

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
)

type SMTPOptions struct {
	RejectSender    string
	RejectRecipient string
}

type SMTP struct {
	listener net.Listener
	options  SMTPOptions

	mu       sync.Mutex
	messages [][]byte

	wg sync.WaitGroup
}

func StartSMTP(options ...SMTPOptions) (*SMTP, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}

	server := &SMTP{listener: listener}

	if len(options) > 0 {
		server.options = options[0]
	}

	server.wg.Add(1)

	go server.serve()

	return server, nil
}

func (s *SMTP) Addr() string {
	return s.listener.Addr().String()
}

func (s *SMTP) Messages() [][]byte {
	s.mu.Lock()
	defer s.mu.Unlock()

	messages := make([][]byte, len(s.messages))
	copy(messages, s.messages)

	return messages
}

func (s *SMTP) Close() error {
	err := s.listener.Close()
	s.wg.Wait()

	return err
}

func (s *SMTP) serve() {
	defer s.wg.Done()

	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}

		s.wg.Add(1)

		go func() {
			defer s.wg.Done()

			s.handle(conn)
		}()
	}
}

func (s *SMTP) handle(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	write := func(line string) {
		fmt.Fprintf(writer, "%s\r\n", line)
		writer.Flush()
	}

	write("220 localhost SMTP test server ready")

	var sender, recipient string

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}

		line = strings.TrimRight(line, "\r\n")
		command := strings.ToUpper(line)

		switch {
		case strings.HasPrefix(command, "EHLO"), strings.HasPrefix(command, "HELO"):
			write("250-localhost")
			write("250-SIZE 10485760")
			write("250 HELP")

		case strings.HasPrefix(command, "MAIL FROM:"):
			sender = addressOf(line)

			if s.options.RejectSender != "" && strings.EqualFold(sender, s.options.RejectSender) {
				write("553 sender address rejected")
				continue
			}

			write("250 OK")

		case strings.HasPrefix(command, "RCPT TO:"):
			if sender == "" {
				write("503 need MAIL command")
				continue
			}

			recipient = addressOf(line)

			if s.options.RejectRecipient != "" && strings.EqualFold(recipient, s.options.RejectRecipient) {
				write("550 recipient address rejected")
				continue
			}

			write("250 OK")

		case command == "DATA":
			if sender == "" || recipient == "" {
				write("503 need MAIL and RCPT commands")
				continue
			}

			write("354 End data with <CR><LF>.<CR><LF>")

			message, err := readData(reader)
			if err != nil {
				return
			}

			s.mu.Lock()
			s.messages = append(s.messages, message)
			s.mu.Unlock()

			write("250 Message accepted")

		case command == "RSET":
			sender, recipient = "", ""
			write("250 OK")

		case command == "NOOP":
			write("250 OK")

		case command == "QUIT":
			write("221 Bye")
			return

		default:
			write("502 command not implemented")
		}
	}
}

func readData(reader *bufio.Reader) ([]byte, error) {
	var builder strings.Builder

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
		}

		if line == ".\r\n" || line == ".\n" {
			return []byte(builder.String()), nil
		}

		if strings.HasPrefix(line, "..") {
			line = line[1:]
		}

		builder.WriteString(line)
	}
}

func addressOf(line string) string {
	start := strings.Index(line, "<")
	end := strings.Index(line, ">")

	if start < 0 || end <= start {
		return ""
	}

	return line[start+1 : end]
}
