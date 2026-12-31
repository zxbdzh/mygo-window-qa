package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	var buf bytes.Buffer
	if err := run([]string{"version"}, &buf); err != nil || buf.String() != "0.1.0\n" {
		t.Fatal(buf.String(), err)
	}
	for _, cmd := range []string{"eval", "act", "input", "capture -window 0", "tree -socket @x", "windows -socket tcp:localhost:1234", "windows -socket relative.sock", "demo -socket test -app x -out dir"} {
		if err := run(strings.Fields(cmd), io.Discard); err == nil {
			t.Errorf("accepted %q", cmd)
		}
	}
}

func TestExplicitNativeWindow(t *testing.T) {
	a := window{ID: 1, Kind: "content"}
	b := window{ID: 2, Kind: "page"}
	if err := selectWindow([]window{a, b}, 1); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int{0, 2, 3} {
		if selectWindow([]window{a, b}, id) == nil {
			t.Errorf("accepted %d", id)
		}
	}
	if selectWindow([]window{a, a}, 1) == nil {
		t.Fatal("accepted ambiguous window")
	}
}

func TestOutputIsExclusive(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "run")
	if err := newDir(dir); err != nil {
		t.Fatal(err)
	}
	if err := writeNew(dir, "result.json", []byte("first")); err != nil {
		t.Fatal(err)
	}
	if newDir(dir) == nil || writeNew(dir, "result.json", nil) == nil {
		t.Fatal("reused existing output")
	}
	data, err := os.ReadFile(filepath.Join(dir, "result.json"))
	if err != nil || string(data) != "first" {
		t.Fatal("data lost", err)
	}
}

func TestPositionsAndKeys(t *testing.T) {
	row := func(key string, pos int) element {
		return element{node: node{ID: fmt.Sprint(pos), Role: "listItem", Pos: pos, Size: 12, Bounds: bounds{Width: 100, Height: 58}}, Key: key}
	}
	nodes := []element{row("market", 2), row("pier", 1)}
	want := []string{"pier", "market"}
	if got, err := checkOrder(nodes, want); err != nil || !slices.Equal(got, want) {
		t.Fatal(got, err)
	}
	for _, bad := range [][]element{nodes[:1], {nodes[0], nodes[1], nodes[0]}, {row("pier", 2), row("market", 1)}, {row("market", 2), row("pier", 2)}} {
		if _, err := checkOrder(bad, want); err == nil {
			t.Fatal("accepted invalid order", bad)
		}
	}
}

func TestProtocolPrivacyAndResponseID(t *testing.T) {
	local, peer := net.Pipe()
	defer local.Close()
	c := client{Conn: local, lines: bufio.NewScanner(local)}
	go func() {
		defer peer.Close()
		sc := bufio.NewScanner(peer)
		for _, reply := range []string{
			`{"id":1,"result":{"windows":[{"id":7,"kind":"content","title":"PRIVATE","url":"PRIVATE"}]}}`,
			`{"id":2,"result":{"window":7,"nodes":[{"id":"18446744073709551615","role":"textField","key":"PRIVATE","label":"PRIVATE","value":"PRIVATE"}]}}`,
			`{"id":99,"result":{"window":7,"nodes":[]}}`,
			`{"id":4,"result":{"window":8,"nodes":[]}}`,
			`{"id":5,"result":{"png":"eA==","width":1,"height":1}}`,
		} {
			if !sc.Scan() {
				return
			}
			fmt.Fprintln(peer, reply)
		}
	}()
	ws, err := c.windows()
	if err != nil || len(ws) != 1 || ws[0].Title != "PRIVATE" || ws[0].ID != 7 {
		t.Fatal(ws, err)
	}
	nodes, err := c.tree(7)
	if err != nil || len(nodes) != 1 || nodes[0].ID != "18446744073709551615" || nodes[0].Key != "PRIVATE" {
		t.Fatal(nodes, err)
	}
	summary, err := json.Marshal([]any{ws, nodes[0].node})
	if err != nil || bytes.Contains(summary, []byte("PRIVATE")) {
		t.Fatal("private data in summary", err)
	}
	if _, err = c.tree(7); err == nil {
		t.Fatal("ignored mismatched response ID")
	}
	if _, err = c.tree(7); err == nil {
		t.Fatal("ignored mismatched window ID")
	}
	if _, err = c.capture(7); err == nil {
		t.Fatal("accepted corrupt PNG")
	}
}
