package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// claude と codex のサブコマンドがあることを確認する
func TestRoot_claudeとcodexがある(t *testing.T) {
	root := newRootCmd()
	for _, name := range []string{"claude", "codex"} {
		c, _, err := root.Find([]string{name})
		if err != nil || c.Name() != name {
			t.Errorf("%s が見つからない: %v", name, err)
		}
	}
}

// サブコマンドの後ろの引数はフラグも含めてそのまま公式 CLI へ渡すことを確認する
func TestRoot_引数をそのまま渡す(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var gotName string
	var gotArgs []string
	root := newRootCmd()
	run = func(name string, args []string, wordsPath string) (int, error) {
		gotName, gotArgs = name, args
		return 0, nil
	}
	t.Cleanup(func() { run = runAgent })
	root.SetArgs([]string{"codex", "--help", "-m", "x"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if gotName != "codex" || !reflect.DeepEqual(gotArgs, []string{"--help", "-m", "x"}) {
		t.Errorf("name=%q args=%q", gotName, gotArgs)
	}
}

// 登録語ファイルがなければ先にエディタで開き、閉じたらそのまま起動することを確認する
func TestRunAgent_登録語ファイルがなければ編集してから起動する(t *testing.T) {
	path := filepath.Join(t.TempDir(), "aimai", "words.txt")
	t.Setenv("EDITOR", "printf x >")
	code, err := runAgent("sh", []string{"-c", "exit 0"}, path)
	if err != nil || code != 0 {
		t.Fatalf("code=%d err=%v", code, err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "x" {
		t.Errorf("got %q", b)
	}
}

// 引数なしではヘルプを表示することを確認する
func TestRoot_引数なしはヘルプ(t *testing.T) {
	root := newRootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs(nil)
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "claude") {
		t.Errorf("out = %q", out.String())
	}
}

// 起動の前に、登録語の件数と CLI 名を渡してスプラッシュを出すことを確認する
func TestRunAgent_起動前にスプラッシュを出す(t *testing.T) {
	path := filepath.Join(t.TempDir(), "words.txt")
	if err := os.WriteFile(path, []byte("a\nb\nc\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var gotWords int
	var gotName string
	playSplash = func(words int, name string) { gotWords, gotName = words, name }
	t.Cleanup(func() { playSplash = defaultSplash })
	if _, err := runAgent("sh", []string{"-c", "exit 0"}, path); err != nil {
		t.Fatal(err)
	}
	if gotWords != 3 || gotName != "sh" {
		t.Errorf("words=%d name=%q", gotWords, gotName)
	}
}
