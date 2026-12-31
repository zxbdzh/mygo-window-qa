package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type report struct {
	Version  string   `json:"version"`
	Source   string   `json:"source"`
	OK       bool     `json:"ok"`
	Step     string   `json:"step"`
	Before   []string `json:"before,omitempty"`
	After    []string `json:"after,omitempty"`
	Restored []string `json:"restored,omitempty"`
	Files    []string `json:"files,omitempty"`
}

func demo(app, dir string, stdout io.Writer) error {
	r := report{Version: version, Source: "mygo-framework", Step: "launch"}
	err := launch(app, dir, &r)
	if err == nil {
		r.OK = true
		r.Step = "done"
	}
	data, merr := json.Marshal(r)
	if merr != nil {
		return merr
	}
	data = append(data, '\n')
	if werr := writeNew(dir, "result.json", data); werr != nil {
		return errors.Join(err, werr)
	}
	_, werr := stdout.Write(data)
	if err != nil {
		return fmt.Errorf("demo %s: %w", r.Step, err)
	}
	return werr
}

func launch(app, dir string, r *report) (err error) {
	private := filepath.Join(os.TempDir(), "qa-"+rand.Text()[:16])
	if !localPath(private) {
		return errors.New("expected a local temporary directory")
	}
	if err := privateDir(private); err != nil {
		return err
	}
	socket := filepath.Join(private, "qa.sock")
	// 仅清理本次创建的两个路径，绝不递归清空调用者的目录。
	defer os.Remove(private)
	defer os.Remove(socket)
	if len(socket) > 103 {
		return errors.New("temporary socket path too long, use a shorter private temp directory")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	child := exec.CommandContext(ctx, app)
	child.Env = append(os.Environ(), "MYGO_AUTOMATION="+socket, "MYGO_GPU=0")
	hideConsole(child)
	pipe, err := child.StdinPipe()
	if err != nil {
		return err
	}
	if err = child.Start(); err != nil {
		pipe.Close()
		return errors.New("cannot launch sortable")
	}
	done := make(chan error, 1)
	go func() { done <- child.Wait(); close(done) }()
	defer func() {
		pipe.Close()
		select {
		case exit := <-done:
			if err == nil && exit != nil {
				err = errors.New("sortable did not exit cleanly")
			}
		case <-time.After(3 * time.Second):
			cancel()
			<-done
			if err == nil {
				err = errors.New("sortable did not exit in time")
			}
		}
	}()
	r.Step = "connect"
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-done:
			return errors.New("sortable exited before connecting")
		case <-time.After(40 * time.Millisecond):
		}
		c, e := dial(socket)
		if e != nil {
			continue
		}
		defer c.Close()
		for time.Now().Before(deadline) {
			ws, e := c.windows()
			if e != nil {
				return e
			}
			if len(ws) == 0 {
				time.Sleep(40 * time.Millisecond)
				continue
			}
			// 交互只能发往这个进程约定的唯一隐藏窗口，不回退到焦点窗口。
			if len(ws) != 1 || ws[0].Title != "Field Notes / "+filepath.Base(private) || ws[0].Visible || selectWindow(ws, ws[0].ID) != nil {
				return errors.New("expected one hidden sortable window for this run")
			}
			return exercise(c, ws[0].ID, dir, r)
		}
	}
	return errors.New("timed out waiting for sortable automation")
}

func find(nodes []element, key, role string) (element, error) {
	var found element
	count := 0
	for _, n := range nodes {
		if n.Key == key {
			found = n
			count++
		}
	}
	if count != 1 || found.Role != role || found.ID == "" || found.Bounds.Width <= 0 || found.Bounds.Height <= 0 {
		return element{}, fmt.Errorf("expected one %s named %s", role, key)
	}
	return found, nil
}

// 虚拟列表只承诺当前渲染的行。按无障碍序号核对前四行，避免依赖节点遍历顺序。
func checkOrder(nodes []element, want []string) ([]string, error) {
	got := make([]string, len(want))
	for i, key := range want {
		row, err := find(nodes, key, "listItem")
		if err != nil {
			return nil, err
		}
		if row.Pos != i+1 || row.Size != 12 {
			return nil, fmt.Errorf("expected %s at %d of 12, got %d of %d", key, i+1, row.Pos, row.Size)
		}
		got[i] = row.Key.(string)
	}
	return got, nil
}

func (c *client) input(id int, kind string, b bounds, fraction, dy float64) error {
	event := map[string]any{"type": kind, "x": b.X + b.Width/2, "y": b.Y + b.Height*fraction}
	if kind == "wheel" {
		event["dy"] = dy
		event["precise"] = true
	}
	return c.call("input", map[string]any{"window": id, "events": []any{event}}, nil)
}

func (c *client) drag(id int, nodes []element, target string, at float64) error {
	from, err := find(nodes, "market", "listItem")
	if err != nil {
		return err
	}
	to, err := find(nodes, target, "listItem")
	if err != nil {
		return err
	}
	// 分帧跨过拖动阈值，落点在目标行中线的指定一侧。
	for _, step := range []struct {
		kind     string
		b        bounds
		fraction float64
	}{
		{"pointerMove", from.Bounds, .5}, {"pointerDown", from.Bounds, .5},
		{"pointerMove", from.Bounds, .8}, {"pointerMove", to.Bounds, at}, {"pointerUp", to.Bounds, at},
	} {
		if err := c.input(id, step.kind, step.b, step.fraction, 0); err != nil {
			return err
		}
	}
	return nil
}

func (c *client) waitTree(id int, scrollTop *bounds, check func([]element) error) ([]element, error) {
	deadline := time.Now().Add(2 * time.Second)
	for {
		// 重排可能晚于第一帧生效，旧锚点重新定位后还需再次回顶。
		if scrollTop != nil {
			if err := c.input(id, "wheel", *scrollTop, .5, -scrollTop.Height*12); err != nil {
				return nil, err
			}
		}
		nodes, err := c.tree(id)
		if err != nil {
			return nil, err
		}
		err = check(nodes)
		if err == nil || !time.Now().Before(deadline) {
			return nodes, err
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func exercise(c *client, id int, dir string, r *report) error {
	start := []string{"pier", "market", "garden", "mill"}
	r.Step = "tree"
	nodes, err := c.waitTree(id, nil, func(nodes []element) error {
		_, err := checkOrder(nodes, start)
		return err
	})
	if err != nil {
		return err
	}
	first, _ := find(nodes, start[0], "listItem")
	anchor, _ := find(nodes, "mill", "listItem")
	b := anchor.Bounds
	// 虚拟列表会跟随旧首项。固定在原第 4 行滚回顶部，不能把预渲染的首行当作可见行。
	top := func(want []string) ([]string, error) {
		if err := c.input(id, "pointerMove", b, .5, 0); err != nil {
			return nil, err
		}
		var order []string
		nodes, err = c.waitTree(id, &b, func(current []element) error {
			var mismatch error
			order, mismatch = checkOrder(current, want)
			if mismatch != nil {
				return mismatch
			}
			row, _ := find(current, want[0], "listItem")
			if row.Bounds.Y < first.Bounds.Y-1 || row.Bounds.Y > first.Bounds.Y+1 {
				return errors.New("list did not return to the top")
			}
			return nil
		})
		return order, err
	}
	reverse, err := find(nodes, "reverse", "button")
	if err != nil {
		return err
	}
	r.Step = "act"
	if err = c.call("act", map[string]any{"window": id, "id": reverse.ID, "action": "press"}, nil); err != nil {
		return err
	}
	if _, err = top([]string{"light", "beach", "bridge", "pines"}); err != nil {
		return err
	}
	r.Step = "click"
	reset, err := find(nodes, "reset", "button")
	if err != nil {
		return err
	}
	if err = c.input(id, "click", reset.Bounds, .5, 0); err != nil {
		return err
	}
	if _, err = top(start); err != nil {
		return err
	}
	r.Step = "wheel"
	if err = c.input(id, "wheel", b, .5, b.Height*2); err != nil {
		return err
	}
	_, err = c.waitTree(id, nil, func(current []element) error {
		lower, err := find(current, "mill", "listItem")
		if err != nil {
			return err
		}
		if lower.Bounds.Y >= b.Y-1 {
			return errors.New("wheel did not scroll the list")
		}
		return nil
	})
	if err != nil {
		return err
	}
	snapshot := func(name string, want []string, order *[]string) ([]byte, error) {
		*order, err = top(want)
		if err != nil {
			return nil, err
		}
		data, err := c.capture(id)
		if err != nil {
			return nil, err
		}
		if err = writeNew(dir, name, data); err != nil {
			return nil, err
		}
		r.Files = append(r.Files, name)
		return data, nil
	}
	r.Step = "before"
	before, err := snapshot("before.png", start, &r.Before)
	if err != nil {
		return err
	}
	r.Step = "drag"
	if err = c.drag(id, nodes, "mill", .8); err != nil {
		return err
	}
	after, err := snapshot("after.png", []string{"pier", "garden", "mill", "market"}, &r.After)
	if err != nil {
		return err
	}
	if bytes.Equal(before, after) {
		return errors.New("framework capture did not change")
	}
	r.Step = "restore"
	if err = c.drag(id, nodes, "garden", .2); err != nil {
		return err
	}
	if _, err = snapshot("restored.png", r.Before, &r.Restored); err != nil {
		return err
	}
	r.Step = "exit"
	return nil
}
