package smtpclient

import (
	"bufio"
	"fmt"
	"io"
	"net"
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
	greeting Reply
}

func Dial(addr string, options ...Option) (*Client, error) {
	conn, err := net.DialTimeout("tcp", addr, defaultTimeout)
	if err != nil {
		return nil, fmt.Errorf("smtp: dial %s: %w", addr, err)
	}

	client := New(conn, options...)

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

func (c *Client) Hello(name string) (Reply, error) {
	return c.expect("EHLO "+name, 250)
}

func (c *Client) Mail(from string) (Reply, error) {
	return c.expect("MAIL FROM:<"+from+">", 250)
}

func (c *Client) Rcpt(to string) (Reply, error) {
	return c.expect("RCPT TO:<"+to+">", 250, 251)
}

func (c *Client) Data() (Reply, error) {
	return c.expect("DATA", 354)
}

func (c *Client) WriteMessage(message []byte) (Reply, error) {
	if err := c.conn.SetWriteDeadline(time.Now().Add(c.timeout)); err != nil {
		return Reply{}, err
	}

	if _, err := c.conn.Write(DotStuff(message)); err != nil {
		return Reply{}, fmt.Errorf("smtp: write message: %w", err)
	}

	return c.readAndCheck("message body", 250)
}

func (c *Client) Quit() (Reply, error) {
	reply, err := c.expect("QUIT", 221)
	if err != nil {
		return reply, err
	}

	if err := c.conn.Close(); err != nil {
		return reply, fmt.Errorf("smtp: close connection: %w", err)
	}

	return reply, nil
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
		return fmt.Errorf("smtp: send %q: %w", line, err)
	}

	return nil
}
