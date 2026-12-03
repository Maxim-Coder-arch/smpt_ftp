package testserver

import (
	"bufio"
	"fmt"
	"net"
	"sort"
	"strings"
	"sync"
)

type FTPOptions struct {
	User     string
	Password string
}

type FTP struct {
	listener net.Listener
	options  FTPOptions
	files    map[string][]byte

	wg sync.WaitGroup
}

func StartFTP(files map[string][]byte, options ...FTPOptions) (*FTP, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}

	server := &FTP{
		listener: listener,
		files:    files,
		options: FTPOptions{
			User:     "anonymous",
			Password: "anonymous",
		},
	}

	if len(options) > 0 {
		server.options = options[0]
	}

	server.wg.Add(1)

	go server.serve()

	return server, nil
}

func (s *FTP) Addr() string {
	return s.listener.Addr().String()
}

func (s *FTP) Close() error {
	err := s.listener.Close()
	s.wg.Wait()

	return err
}

func (s *FTP) serve() {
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

func (s *FTP) handle(conn net.Conn) {
	session := &ftpSession{
		server: s,
		conn:   conn,
		reader: bufio.NewReader(conn),
		writer: bufio.NewWriter(conn),
	}

	defer session.close()

	session.reply("220 test FTP server ready")

	for {
		line, err := session.reader.ReadString('\n')
		if err != nil {
			return
		}

		if !session.handleCommand(strings.TrimRight(line, "\r\n")) {
			return
		}
	}
}

func (s *FTP) listing() []byte {
	names := make([]string, 0, len(s.files))

	for name := range s.files {
		names = append(names, name)
	}

	sort.Strings(names)

	var builder strings.Builder

	for _, name := range names {
		fmt.Fprintf(&builder, "-rw-r--r-- 1 ftp ftp %d Jan 01 00:00 %s\r\n", len(s.files[name]), name)
	}

	return []byte(builder.String())
}

func (s *FTP) nameList() []byte {
	names := make([]string, 0, len(s.files))

	for name := range s.files {
		names = append(names, name)
	}

	sort.Strings(names)

	return []byte(strings.Join(names, "\r\n") + "\r\n")
}

type ftpSession struct {
	server  *FTP
	conn    net.Conn
	reader  *bufio.Reader
	writer  *bufio.Writer
	user    string
	passive net.Listener
}

func (s *ftpSession) handleCommand(line string) bool {
	parts := strings.SplitN(line, " ", 2)

	command := strings.ToUpper(parts[0])
	argument := ""

	if len(parts) == 2 {
		argument = parts[1]
	}

	switch command {
	case "USER":
		s.user = argument
		s.reply("331 User name okay, need password")

	case "PASS":
		if s.user == s.server.options.User && argument == s.server.options.Password {
			s.reply("230 User logged in")
			break
		}

		s.reply("530 Login incorrect")

	case "SYST":
		s.reply("215 UNIX Type: L8")

	case "FEAT":
		s.reply("211 End")

	case "TYPE":
		s.reply("200 Type set to " + argument)

	case "PWD":
		s.reply(`257 "/" is the current directory`)

	case "PASV":
		s.enterPassive(false)

	case "EPSV":
		s.enterPassive(true)

	case "LIST":
		s.sendData(s.server.listing())

	case "NLST":
		s.sendData(s.server.nameList())

	case "RETR":
		data, ok := s.server.files[argument]
		if !ok {
			s.reply("550 File not found")
			break
		}

		s.sendData(data)

	case "QUIT":
		s.reply("221 Bye")
		return false

	default:
		s.reply("502 Command not implemented")
	}

	return true
}

func (s *ftpSession) enterPassive(extended bool) {
	s.closePassive()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		s.reply("425 Cannot open passive connection")
		return
	}

	s.passive = listener
	port := listener.Addr().(*net.TCPAddr).Port

	if extended {
		s.reply(fmt.Sprintf("229 Entering Extended Passive Mode (|||%d|)", port))
		return
	}

	s.reply(fmt.Sprintf("227 Entering Passive Mode (127,0,0,1,%d,%d)", port/256, port%256))
}

func (s *ftpSession) sendData(payload []byte) {
	if s.passive == nil {
		s.reply("425 Use PASV or EPSV first")
		return
	}

	s.reply("150 Opening data connection")

	conn, err := s.passive.Accept()
	if err != nil {
		s.reply("425 Cannot open data connection")
		return
	}

	conn.Write(payload)
	conn.Close()

	s.closePassive()

	s.reply("226 Transfer complete")
}

func (s *ftpSession) reply(line string) {
	fmt.Fprintf(s.writer, "%s\r\n", line)
	s.writer.Flush()
}

func (s *ftpSession) closePassive() {
	if s.passive == nil {
		return
	}

	s.passive.Close()
	s.passive = nil
}

func (s *ftpSession) close() {
	s.closePassive()
	s.conn.Close()
}
