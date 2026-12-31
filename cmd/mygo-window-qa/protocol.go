package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"net"
	"path/filepath"
	"strings"
	"time"
)

type window struct {
	ID      int    `json:"id"`
	Kind    string `json:"kind"`
	Visible bool   `json:"visible"`
	Title   string `json:"-"`
}

type bounds struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// 摘要只保留控件结构。标题、URL、标签、键和值可能包含用户数据。
type node struct {
	ID      string   `json:"id"`
	Parent  string   `json:"parent,omitempty"`
	Role    string   `json:"role"`
	Bounds  bounds   `json:"bounds"`
	Actions []string `json:"actions,omitempty"`
	Pos     int      `json:"posInSet,omitempty"`
	Size    int      `json:"setSize,omitempty"`
}

type element struct {
	node
	Key any `json:"key"`
}

type client struct {
	net.Conn
	lines *bufio.Scanner
	seq   int
}

func localPath(path string) bool {
	return filepath.IsAbs(path) && !strings.HasPrefix(filepath.ToSlash(path), "//") && !strings.ContainsRune(path, 0)
}

func dial(path string) (*client, error) {
	if !localPath(path) {
		return nil, errors.New("expected an absolute local filesystem socket path")
	}
	conn, err := net.DialTimeout("unix", path, time.Second)
	if err != nil {
		return nil, errors.New("cannot connect to local automation socket")
	}
	lines := bufio.NewScanner(conn)
	lines.Buffer(make([]byte, 64<<10), 32<<20)
	return &client{Conn: conn, lines: lines}, nil
}

func (c *client) call(method string, params any, out any) error {
	c.seq++
	if err := c.SetDeadline(time.Now().Add(6 * time.Second)); err != nil {
		return err
	}
	req := map[string]any{"id": c.seq, "method": method, "params": params}
	if err := json.NewEncoder(c).Encode(req); err != nil {
		return fmt.Errorf("%s: write failed", method)
	}
	var reply struct {
		ID     int
		Result json.RawMessage
		Error  *struct{ Code string }
	}
	if !c.lines.Scan() || json.Unmarshal(c.lines.Bytes(), &reply) != nil || reply.ID != c.seq {
		return fmt.Errorf("%s: missing, oversized or invalid response", method)
	}
	if reply.Error != nil {
		return fmt.Errorf("%s: automation error %.48q", method, reply.Error.Code)
	}
	if len(reply.Result) == 0 || bytes.Equal(reply.Result, []byte("null")) || (out != nil && json.Unmarshal(reply.Result, out) != nil) {
		return fmt.Errorf("%s: invalid result", method)
	}
	return nil
}

func (c *client) windows() ([]window, error) {
	var r struct {
		Windows []struct {
			window
			Title string
		}
	}
	if err := c.call("windows", nil, &r); err != nil {
		return nil, err
	}
	ws := make([]window, len(r.Windows))
	for i, w := range r.Windows {
		ws[i] = w.window
		ws[i].Title = w.Title
	}
	return ws, nil
}

func selectWindow(ws []window, id int) error {
	matches := 0
	for _, w := range ws {
		if w.ID == id {
			matches++
			if w.Kind != "content" {
				return errors.New("expected a native content window")
			}
		}
	}
	if id <= 0 || matches != 1 {
		return errors.New("specify one existing positive window ID")
	}
	return nil
}

func (c *client) tree(id int) ([]element, error) {
	var r struct {
		Window int
		Nodes  []element
	}
	if err := c.call("tree", map[string]int{"window": id}, &r); err != nil {
		return nil, err
	}
	if r.Window != id || r.Nodes == nil {
		return nil, errors.New("invalid tree or window mismatch")
	}
	return r.Nodes, nil
}

func (c *client) capture(id int) ([]byte, error) {
	var r struct {
		PNG           []byte
		Width, Height int
	}
	if err := c.call("capture", map[string]int{"window": id}, &r); err != nil {
		return nil, err
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(r.PNG))
	if err != nil || cfg.Width != r.Width || cfg.Height != r.Height || int64(cfg.Width)*int64(cfg.Height) > 25_000_000 {
		return nil, errors.New("invalid or oversized framework PNG")
	}
	if _, err = png.Decode(bytes.NewReader(r.PNG)); err != nil {
		return nil, errors.New("corrupt framework PNG")
	}
	return r.PNG, nil
}
