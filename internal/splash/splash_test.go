package splash

import (
	"bytes"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

var ansi = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)

func plain(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = ansi.ReplaceAllString(l, "")
	}
	return out
}

// 伏せる前のコマは、色を除くと AIMAI の AA ロゴになることを確認する
func TestFrame_伏せる前はAIMAIのロゴ(t *testing.T) {
	want := []string{
		"   █████  ██ ███    ███  █████  ██ ",
		"  ██   ██ ██ ████  ████ ██   ██ ██ ",
		"  ███████ ██ ██ ████ ██ ███████ ██ ",
		"  ██   ██ ██ ██  ██  ██ ██   ██ ██ ",
		"  ██   ██ ██ ██      ██ ██   ██ ██ ",
	}
	if got := plain(Frame(0, -1)); !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
}

// 伏せ終わったコマは、M だけが伏せ字になり、A と I は残ることを確認する
func TestFrame_伏せ終わるとMだけ伏せ字(t *testing.T) {
	want := []string{
		"   █████  ██ ▒▒▒    ▒▒▒  █████  ██ ",
		"  ██   ██ ██ ▒▒▒▒  ▒▒▒▒ ██   ██ ██ ",
		"  ███████ ██ ▒▒ ▒▒▒▒ ▒▒ ███████ ██ ",
		"  ██   ██ ██ ▒▒  ▒▒  ▒▒ ██   ██ ██ ",
		"  ██   ██ ██ ▒▒      ▒▒ ██   ██ ██ ",
	}
	if got := plain(Frame(5, -1)); !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
}

// 走査線の行は M だけが ▀ になり、その上の行は伏せ字、下の行は元のままであることを確認する
func TestFrame_走査線の行(t *testing.T) {
	got := plain(Frame(2, 2))
	want := []string{
		"   █████  ██ ▒▒▒    ▒▒▒  █████  ██ ",
		"  ██   ██ ██ ▒▒▒▒  ▒▒▒▒ ██   ██ ██ ",
		"  ███████ ██ ▀▀ ▀▀▀▀ ▀▀ ███████ ██ ",
		"  ██   ██ ██ ██  ██  ██ ██   ██ ██ ",
		"  ██   ██ ██ ██      ██ ██   ██ ██ ",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
}

// Play は伏せ終わったロゴと登録語の件数・CLI 名を書き、待つ処理は差し替えたものを使うことを確認する
func TestPlay_最後に伏せたロゴと件数を書く(t *testing.T) {
	var out bytes.Buffer
	sleeps := 0
	Play(&out, 12, "claude", func(time.Duration) { sleeps++ })
	got := ansi.ReplaceAllString(out.String(), "")
	for _, want := range append(plain(Frame(5, -1)), "masking 12 words → claude") {
		if !strings.Contains(got, want) {
			t.Errorf("%q が出ていない:\n%s", want, got)
		}
	}
	if sleeps == 0 {
		t.Error("待つ処理が呼ばれていない")
	}
}
