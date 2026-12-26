package ptyproxy

import (
	"bytes"
	"io"
	"os/exec"
	"strings"
	"testing"

	"github.com/creack/pty"

	"github.com/yyYank/aimai/internal/filter"
)

// 疑似端末越しに子プロセスへ届く入力から登録語が除かれ、出力はそのまま中継されることを確認する
func TestRun_登録語を除いた入力が子プロセスに届く(t *testing.T) {
	cmd := exec.Command("sh", "-c", `IFS= read -r l; printf 'got:[%s]\n' "$l"`)
	var out bytes.Buffer
	code, err := Run(cmd, strings.NewReader("青空商事向けの認証処理\n"), &out, filter.New([]string{"青空商事向けの"}))
	if err != nil {
		t.Fatal(err)
	}
	if code != 0 {
		t.Errorf("code = %d", code)
	}
	if !strings.Contains(out.String(), "got:[認証処理]") {
		t.Errorf("out = %q", out.String())
	}
	if strings.Contains(out.String(), "青空商事") {
		t.Errorf("登録語が残っている: %q", out.String())
	}
}

// 子プロセスの終了コードを返すことを確認する
func TestRun_終了コードを返す(t *testing.T) {
	cmd := exec.Command("sh", "-c", "exit 3")
	code, err := Run(cmd, strings.NewReader(""), &bytes.Buffer{}, filter.New(nil))
	if err != nil {
		t.Fatal(err)
	}
	if code != 3 {
		t.Errorf("code = %d", code)
	}
}

// コマンドが見つからないときはエラーを返すことを確認する
func TestRun_起動できなければエラー(t *testing.T) {
	cmd := exec.Command("aimai-no-such-command")
	if _, err := Run(cmd, strings.NewReader(""), &bytes.Buffer{}, filter.New(nil)); err == nil {
		t.Error("err = nil")
	}
}

// 入力が端末のとき、子プロセスが起動直後から同じ端末サイズを読めることを確認する
func TestRun_起動直後から端末サイズが伝わる(t *testing.T) {
	ptmx, tty, err := pty.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer ptmx.Close()
	defer tty.Close()
	if err := pty.Setsize(tty, &pty.Winsize{Rows: 33, Cols: 123}); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("stty", "size")
	var out bytes.Buffer
	if _, err := Run(cmd, tty, &out, filter.New(nil)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "33 123") {
		t.Errorf("out = %q", out.String())
	}
}

// oneByteReader は1回の Read で1バイトずつ返し、1文字ずつのタイピングをまねる
type oneByteReader struct{ b []byte }

func (r *oneByteReader) Read(p []byte) (int, error) {
	if len(r.b) == 0 {
		return 0, io.EOF
	}
	p[0] = r.b[0]
	r.b = r.b[1:]
	return 1, nil
}

// 1文字ずつ届いた入力でも、登録語が子プロセスに届かないことを確認する
func TestRun_1文字ずつの入力でも登録語が届かない(t *testing.T) {
	cmd := exec.Command("sh", "-c", `IFS= read -r l; printf 'got:[%s]\n' "$l"`)
	var out bytes.Buffer
	in := &oneByteReader{b: []byte("my secret plan\n")}
	if _, err := Run(cmd, in, &out, filter.New([]string{"secret"})); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "got:[my  plan]") {
		t.Errorf("out = %q", out.String())
	}
}
