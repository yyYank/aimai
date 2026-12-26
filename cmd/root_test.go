package cmd

import (
	"bytes"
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

// 登録語ファイルがなければ、起動せずにパスを含むエラーを返すことを確認する
func TestRunAgent_登録語ファイルがなければエラー(t *testing.T) {
	path := filepath.Join(t.TempDir(), "words.txt")
	_, err := runAgent("sh", []string{"-c", "exit 0"}, path)
	if err == nil || !strings.Contains(err.Error(), path) {
		t.Errorf("err = %v", err)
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
