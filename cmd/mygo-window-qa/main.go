// Command mygo-window-qa inspects native MyGo windows over a local socket.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const version = "0.1.0"
const usage = `mygo-window-qa version
mygo-window-qa demo -app <sortable executable> -out <new directory>
mygo-window-qa windows -socket <absolute path>
mygo-window-qa tree -socket <absolute path> -window <id>
mygo-window-qa capture -socket <absolute path> -window <id> -out <new directory>
Captures are MyGo framework PNGs and may contain private window content.`

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	cmd := args[0]
	if len(args) == 1 {
		switch cmd {
		case "version", "--version", "-version":
			_, err := fmt.Fprintln(stdout, version)
			return err
		case "help", "--help", "-h":
			_, err := fmt.Fprintln(stdout, usage)
			return err
		}
	}
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var socket, app, dir string
	var id int
	switch cmd {
	case "demo":
		fs.StringVar(&app, "app", "", "trusted sortable executable")
	case "windows", "tree", "capture":
		fs.StringVar(&socket, "socket", "", "local automation socket")
		if cmd != "windows" {
			fs.IntVar(&id, "window", 0, "native window ID")
		}
	default:
		return errors.New(usage)
	}
	if cmd == "demo" || cmd == "capture" {
		fs.StringVar(&dir, "out", "", "new directory")
	}
	if err := fs.Parse(args[1:]); err != nil || fs.NArg() != 0 {
		return errors.New(usage)
	}
	if cmd == "demo" {
		if app == "" || dir == "" {
			return errors.New(usage)
		}
		exe, err := filepath.Abs(app)
		if err != nil || !localPath(exe) {
			return errors.New("expected a local executable path")
		}
		if fi, err := os.Stat(exe); err != nil || !fi.Mode().IsRegular() {
			return errors.New("expected a local sortable executable")
		}
		if err := newDir(dir); err != nil {
			return err
		}
		return demo(exe, dir, stdout)
	}
	if socket == "" || (cmd != "windows" && id <= 0) || (cmd == "capture" && dir == "") {
		return errors.New(usage)
	}
	c, err := dial(socket)
	if err != nil {
		return err
	}
	defer c.Close()
	ws, err := c.windows()
	if err != nil {
		return err
	}
	enc := json.NewEncoder(stdout)
	if cmd == "windows" {
		return enc.Encode(map[string]any{"windows": ws})
	}
	if err = selectWindow(ws, id); err != nil {
		return err
	}
	if cmd == "tree" {
		elements, err := c.tree(id)
		if err != nil {
			return err
		}
		nodes := make([]node, len(elements))
		for i, e := range elements {
			nodes[i] = e.node
		}
		return enc.Encode(map[string]any{"window": id, "nodes": nodes})
	}
	if err = newDir(dir); err != nil {
		return err
	}
	data, err := c.capture(id)
	if err != nil {
		return err
	}
	if err = writeNew(dir, "framework.png", data); err != nil {
		return err
	}
	return enc.Encode(map[string]any{"window": id, "source": "mygo-framework", "file": "framework.png"})
}

func newDir(path string) error {
	path, err := filepath.Abs(path)
	if err != nil || !localPath(path) {
		return errors.New("expected a local output directory")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	if err := privateDir(path); err != nil {
		return errors.New("-out must be a new writable directory")
	}
	return nil
}

func writeNew(dir, name string, data []byte) error {
	f, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	return errors.Join(err, f.Close())
}
