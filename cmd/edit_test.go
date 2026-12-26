package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// $EDITOR に登録語ファイルのパスを渡して開き、ファイルがなければ作ることを確認する
func TestEdit_EDITORで登録語ファイルを開く(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	out := filepath.Join(t.TempDir(), "opened")
	t.Setenv("EDITOR", "printf %s > "+out)
	root := newRootCmd()
	root.SetArgs([]string{"edit"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, ".config", "aimai", "words.txt")
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != want {
		t.Errorf("opened %q, want %q", b, want)
	}
	if _, err := os.Stat(want); err != nil {
		t.Errorf("登録語ファイルが作られていない: %v", err)
	}
}

// $EDITOR が未設定ならエラーにして、ファイルも作らないことを確認する
func TestEdit_EDITORがなければエラー(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("EDITOR", "")
	root := newRootCmd()
	root.SetArgs([]string{"edit"})
	err := root.Execute()
	if err == nil || !strings.Contains(err.Error(), "$EDITOR") {
		t.Errorf("err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "aimai", "words.txt")); err == nil {
		t.Error("ファイルが作られている")
	}
}
