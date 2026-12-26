package cmd

import (
	"os"
	"path/filepath"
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

// $EDITOR が未設定なら vi で登録語ファイルを開くことを確認する
func TestEdit_EDITORがなければviで開く(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("EDITOR", "")
	out := fakeVi(t)
	root := newRootCmd()
	root.SetArgs([]string{"edit"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, ".config", "aimai", "words.txt"); string(b) != want {
		t.Errorf("opened %q, want %q", b, want)
	}
}

// fakeVi は開いたパスを書き出す偽の vi を PATH の先頭に置き、書き出し先を返す。
func fakeVi(t *testing.T) string {
	t.Helper()
	bin := t.TempDir()
	out := filepath.Join(t.TempDir(), "opened")
	script := "#!/bin/sh\nprintf %s \"$1\" > " + out + "\n"
	if err := os.WriteFile(filepath.Join(bin, "vi"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return out
}
