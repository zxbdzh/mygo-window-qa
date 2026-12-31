// Command sortable displays a native, in-memory field trip itinerary.
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/plugins/automation"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type stop struct{ key, name, area, color string }

var route = []stop{
	{"pier", "Ferry pier", "Waterfront", "#007F79"},
	{"market", "Flower market", "Old town", "#BB4A50"},
	{"garden", "Glasshouse", "Botanical park", "#467938"},
	{"mill", "Paper mill", "West bank", "#945A20"},
	{"plaza", "Sun dial plaza", "Old town", "#BB4A50"},
	{"tower", "Clock tower", "Old town", "#BB4A50"},
	{"studio", "Ceramics studio", "West bank", "#945A20"},
	{"cove", "Shelter cove", "Waterfront", "#007F79"},
	{"pines", "Pine trail", "Botanical park", "#467938"},
	{"bridge", "Canal bridge", "West bank", "#945A20"},
	{"beach", "Pebble beach", "Waterfront", "#007F79"},
	{"light", "Lighthouse", "Waterfront", "#007F79"},
}

func routeButton(label, key string, face, hover, pressed, text s.Color, padding s.Attr, click func()) {
	ui.ButtonBase().Label(label).Key(key).OnClick(click).Style(
		padding, s.Radius(6), s.BorderWidth(2), s.BorderColor(face), s.Background(face),
		s.Hover(s.Background(hover)), s.Pressed(s.Background(pressed)),
		s.Focused(s.BorderColor(text)),
	).Children(func() {
		// 直接指定标签颜色，避免继承页面的深色正文。
		ui.Text(label).Style(s.TextColor(text), s.NoWrap(true), s.MaxLines(1))
	})
}

func itinerary() {
	stops := ui.NewSignalFunc(slices.Clone(route), slices.Equal[[]stop])
	ink, muted, accent := s.Hex("#152F39"), s.Hex("#516970"), s.Hex("#00776D")
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(28), s.Gap(16), s.Background(s.Hex("#F1F6F5")), s.TextColor(ink)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
				ui.Text("FIELD NOTES   /   12 STOPS").Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(accent))
				ui.Text("A day by the bay").Style(s.FontSize(27), s.FontWeight(s.Bold), s.TextColor(ink))
			})
			// 从原按钮内边距中预留焦点边框，保持两种按钮各自的尺寸。
			routeButton("Reverse", "reverse", accent, s.Hex("#005E57"), s.Hex("#00443F"), s.Hex("#FFFFFF"), s.Padding(5, 13), func() {
				next := slices.Clone(stops.Peek())
				slices.Reverse(next)
				stops.Set(next)
			})
			routeButton("Reset", "reset", s.Hex("#D6E9E6"), s.Hex("#BBDAD5"), s.Hex("#98C6BF"), ink, s.Padding(4, 12), func() {
				stops.Set(slices.Clone(route))
			})
		})
		ui.Text("Drag a stop to change the route. Scroll to see all 12 stops.").Style(s.FontSize(14), s.TextColor(muted))
		list := ui.List(stops, func(p stop) string { return p.key }, func(p stop, row ui.ListRow) {
			ui.Row().Style(s.Height(58), s.Grow(1), s.Align(s.Center), s.Padding(0, 16), s.Gap(14)).Children(func() {
				ui.Text(func() string { return fmt.Sprintf("%02d", row.Index()+1) }).Style(s.FontSize(13), s.TextColor(muted), s.Width(24))
				ui.Box().Style(s.Width(5), s.Height(24), s.Radius(3), s.Background(s.Hex(p.color)))
				ui.Text(p.name).Style(s.Grow(1), s.FontSize(16), s.FontWeight(s.Bold), s.TextColor(ink))
				ui.Text(p.area).Style(s.FontSize(13), s.TextColor(muted))
				ui.Column().Style(s.Gap(3)).Children(func() {
					for range 3 {
						ui.Box().Style(s.Width(15), s.Height(2), s.Radius(1), s.Background(muted))
					}
				})
			})
		}).RowHeight(58).RowLabel(func(p stop) string { return p.name }).Reorder(func(rows []int, to int) {
			stops.Set(ui.MoveItems(stops.Peek(), rows, to))
		})
		list.RowStyle(s.Of(s.Radius(8), s.Hover(s.Background(s.Hex("#E5F5F1")))))
		list.Style(s.Grow(1), s.Height(0), s.Padding(6), s.Radius(13), s.Background(s.Hex("#FFFFFF")))
		list.Element.Label("Itinerary").Key("route")
	})
}

func main() {
	show := flag.Bool("show", false, "open an interactive window")
	flag.Parse()
	title := "Field Notes"
	if !*show {
		socket := os.Getenv("MYGO_AUTOMATION")
		if socket == "" {
			log.Fatal("use the demo command or pass -show")
		}
		title += " / " + filepath.Base(filepath.Dir(socket))
	}
	mygo.App.WhenReady(func() {
		minWidth := 540
		if *show {
			minWidth = 600
		}
		mygo.NewWindow(mygo.WindowOptions{Title: title, Width: 600, Height: 620, MinWidth: minWidth, MinHeight: 440, Hidden: !*show, Content: ui.View(itinerary)})
		if !*show {
			// 父进程关闭管道即退出，意外断开或超时也不留下隐藏窗口。
			time.AfterFunc(35*time.Second, mygo.App.Quit)
			go func() { _, _ = io.Copy(io.Discard, os.Stdin); mygo.App.Quit() }()
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
