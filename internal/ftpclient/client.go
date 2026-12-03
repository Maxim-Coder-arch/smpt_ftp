package ftpclient

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
)

const defaultTimeout = 10 * time.Second

type Option func(*Client)

func WithTimeout(timeout time.Duration) Option {
	return func(client *Client) {
		client.timeout = timeout
	}
}

func WithTrace(writer io.Writer) Option {
	return func(client *Client) {
		client.trace = writer
	}
}

type Client struct {
	conn     net.Conn
	reader   *bufio.Reader
	timeout  time.Duration
	trace    io.Writer
	host     string
	greeting Reply
}

func Dial(addr string, options ...Option) (*Client, error) {
	conn, err := net.DialTimeout("tcp", addr, defaultTimeout)
	if err != nil {
		return nil, fmt.Errorf("ftp: dial %s: %w", addr, err)
	}

	client := New(conn, options...)

	if host, _, err := net.SplitHostPort(addr); err == nil {
		client.host = host
	}

	reply, err := client.ReadReply()
	if err != nil {
		conn.Close()

		return nil, err
	}

	if err := reply.check("greeting", 220); err != nil {
		conn.Close()

		return nil, err
	}

	client.greeting = reply

	return client, nil
}

func New(conn net.Conn, options ...Option) *Client {
	client := &Client{
		conn:    conn,
		reader:  bufio.NewReader(conn),
		timeout: defaultTimeout,
	}

	for _, option := range options {
		option(client)
	}

	return client
}

func (c *Client) Greeting() Reply {
	return c.greeting
}

func (c *Client) Login(user, password string) error {
	reply, err := c.expect("USER "+user, 230, 331)
	if err != nil {
		return err
	}

	if reply.Code == 230 {
		return nil
	}

	_, err = c.expect("PASS "+password, 202, 230)

	return err
}

func (c *Client) Pasv() (string, error) {
	reply, err := c.expect("PASV", 227)
	if err != nil {
		return "", err
	}

	host, port, err := ParsePassive(reply.lastLine())
	if err != nil {
		return "", err
	}

	return c.resolveDataAddress(host, port), nil
}

func (c *Client) List(path string) ([]string, error) {
	command := "LIST"
	if path != "" {
		command += " " + path
	}

	data, err := c.transfer(command)
	if err != nil {
		return nil, err
	}

	var lines []string

	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		if line != "" {
			lines = append(lines, line)
		}
	}

	return lines, nil
}

func (c *Client) Retrieve(name string) ([]byte, error) {
	return c.transfer("RETR " + name)
}

func (c *Client) Quit() error {
	if _, err := c.expect("QUIT", 221); err != nil {
		return err
	}

	return c.Close()
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) ReadReply() (Reply, error) {
	if err := c.conn.SetReadDeadline(time.Now().Add(c.timeout)); err != nil {
		return Reply{}, err
	}

	reply, err := readReply(c.reader)
	if err != nil {
		return Reply{}, err
	}

	if c.trace != nil {
		for _, line := range reply.Lines {
			fmt.Fprintf(c.trace, "S: %s\n", line)
		}
	}

	return reply, nil
}

func (c *Client) transfer(command string) ([]byte, error) {
	address, err := c.Pasv()
	if err != nil {
		return nil, err
	}

	dataConn, err := net.DialTimeout("tcp", address, c.timeout)
	if err != nil {
		return nil, fmt.Errorf("ftp: dial data connection %s: %w", address, err)
	}

	defer dataConn.Close()

	if err := c.writeLine(command); err != nil {
		return nil, err
	}

	if _, err := c.readAndCheck(command, 125, 150); err != nil {
		return nil, err
	}

	if err := dataConn.SetReadDeadline(time.Now().Add(c.timeout)); err != nil {
		return nil, err
	}

	data, err := io.ReadAll(dataConn)
	if err != nil {
		return nil, fmt.Errorf("ftp: read data: %w", err)
	}

	if _, err := c.readAndCheck(command+" complete", 226, 250); err != nil {
		return nil, err
	}

	return data, nil
}

func (c *Client) expect(command string, codes ...int) (Reply, error) {
	if err := c.writeLine(command); err != nil {
		return Reply{}, err
	}

	return c.readAndCheck(command, codes...)
}

func (c *Client) readAndCheck(command string, codes ...int) (Reply, error) {
	reply, err := c.ReadReply()
	if err != nil {
		return Reply{}, err
	}

	if err := reply.check(command, codes...); err != nil {
		return reply, err
	}

	return reply, nil
}

func (c *Client) writeLine(line string) error {
	if c.trace != nil {
		fmt.Fprintf(c.trace, "C: %s\n", line)
	}

	if err := c.conn.SetWriteDeadline(time.Now().Add(c.timeout)); err != nil {
		return err
	}

	if _, err := io.WriteString(c.conn, line+"\r\n"); err != nil {
		return fmt.Errorf("ftp: send %q: %w", line, err)
	}

	return nil
}

func (c *Client) resolveDataAddress(host string, port int) string {
	if host == "" || host == "0.0.0.0" {
		host = c.host
	}

	return net.JoinHostPort(host, fmt.Sprintf("%d", port))
}
