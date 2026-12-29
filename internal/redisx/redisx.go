// Package redisx is a tiny RESP client covering the commands the game and
// cross servers use for player snapshots (AUTH, SELECT, EXISTS, HSET, HMSET,
// HGET). It keeps one TCP connection guarded by a mutex and reconnects lazily.
package redisx

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Client is a minimal Redis client.
type Client struct {
	addr     string
	password string
	db       int

	mu   sync.Mutex
	conn net.Conn
	rd   *bufio.Reader
}

// New creates a client; no connection is made until the first command.
func New(host string, port int, password string, db int) *Client {
	if host == "" {
		host = "127.0.0.1"
	}
	if port == 0 {
		port = 6379
	}
	return &Client{addr: net.JoinHostPort(host, strconv.Itoa(port)), password: password, db: db}
}

func (c *Client) dialLocked() error {
	conn, err := net.DialTimeout("tcp", c.addr, 3*time.Second)
	if err != nil {
		return err
	}
	c.conn = conn
	c.rd = bufio.NewReader(conn)
	if c.password != "" {
		if _, err := c.doLocked("AUTH", c.password); err != nil {
			c.closeLocked()
			return err
		}
	}
	if c.db != 0 {
		if _, err := c.doLocked("SELECT", strconv.Itoa(c.db)); err != nil {
			c.closeLocked()
			return err
		}
	}
	return nil
}

func (c *Client) closeLocked() {
	if c.conn != nil {
		_ = c.conn.Close()
	}
	c.conn = nil
	c.rd = nil
}

// Close closes the underlying connection.
func (c *Client) Close() {
	c.mu.Lock()
	c.closeLocked()
	c.mu.Unlock()
}

func (c *Client) doLocked(args ...string) (any, error) {
	if c.conn == nil {
		if err := c.dialLocked(); err != nil {
			return nil, err
		}
	}
	_ = c.conn.SetDeadline(time.Now().Add(3 * time.Second))
	var b strings.Builder
	fmt.Fprintf(&b, "*%d\r\n", len(args))
	for _, a := range args {
		fmt.Fprintf(&b, "$%d\r\n%s\r\n", len(a), a)
	}
	if _, err := c.conn.Write([]byte(b.String())); err != nil {
		c.closeLocked()
		return nil, err
	}
	v, err := c.readReplyLocked()
	if err != nil {
		c.closeLocked()
		return nil, err
	}
	return v, nil
}

func (c *Client) readReplyLocked() (any, error) {
	line, err := c.rd.ReadString('\n')
	if err != nil {
		return nil, err
	}
	line = strings.TrimRight(line, "\r\n")
	if line == "" {
		return nil, errors.New("redis: empty reply")
	}
	switch line[0] {
	case '+':
		return line[1:], nil
	case '-':
		return nil, errors.New("redis: " + line[1:])
	case ':':
		n, err := strconv.ParseInt(line[1:], 10, 64)
		return n, err
	case '$':
		n, err := strconv.Atoi(line[1:])
		if err != nil {
			return nil, err
		}
		if n < 0 {
			return nil, nil
		}
		buf := make([]byte, n+2)
		if _, err := readFull(c.rd, buf); err != nil {
			return nil, err
		}
		return string(buf[:n]), nil
	case '*':
		n, err := strconv.Atoi(line[1:])
		if err != nil {
			return nil, err
		}
		if n < 0 {
			return nil, nil
		}
		out := make([]any, 0, n)
		for i := 0; i < n; i++ {
			e, err := c.readReplyLocked()
			if err != nil {
				return nil, err
			}
			out = append(out, e)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("redis: unexpected reply %q", line)
	}
}

func readFull(rd *bufio.Reader, buf []byte) (int, error) {
	total := 0
	for total < len(buf) {
		n, err := rd.Read(buf[total:])
		total += n
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

func (c *Client) run(args ...string) (any, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, err := c.doLocked(args...)
	if err != nil {
		// One retry after reconnect (covers stale connections after idle).
		if err2 := c.dialLocked(); err2 == nil {
			return c.doLocked(args...)
		}
	}
	return v, err
}

// Exists reports whether key exists.
func (c *Client) Exists(key string) (bool, error) {
	v, err := c.run("EXISTS", key)
	if err != nil {
		return false, err
	}
	n, _ := v.(int64)
	return n > 0, nil
}

// HGet returns the field value, and ok=false when the field/key is absent.
func (c *Client) HGet(key, field string) (string, bool, error) {
	v, err := c.run("HGET", key, field)
	if err != nil {
		return "", false, err
	}
	if v == nil {
		return "", false, nil
	}
	s, _ := v.(string)
	return s, true, nil
}

// HSet sets one field of a hash.
func (c *Client) HSet(key, field, value string) error {
	_, err := c.run("HSET", key, field, value)
	return err
}

// HSetMany sets many fields of a hash via HMSET.
func (c *Client) HSetMany(key string, pairs map[string]string) error {
	if len(pairs) == 0 {
		return nil
	}
	args := make([]string, 0, 2+2*len(pairs))
	args = append(args, "HMSET", key)
	for f, v := range pairs {
		args = append(args, f, v)
	}
	_, err := c.run(args...)
	return err
}
