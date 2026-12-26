package words

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// 1行に1語として読み、空行は無視することを確認する
func TestParse_空行を無視して1行1語で読む(t *testing.T) {
	in := "青空商事向けの\n\n青空商事\r\nクソったれの\nProject Orion\n"
	got, err := Parse(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"青空商事向けの", "青空商事", "クソったれの", "Project Orion"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// 前後の空白は語の一部として残す（文字どおりに扱う）ことを確認する
func TestParse_空白だけの行以外は文字どおり残す(t *testing.T) {
	got, err := Parse(strings.NewReader(" a.b* \n   \n\t\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{" a.b* "}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// ファイルから読み込めることを確認する
func TestLoad_ファイルから読む(t *testing.T) {
	path := filepath.Join(t.TempDir(), "words.txt")
	if err := os.WriteFile(path, []byte("x\ny\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{"x", "y"}) {
		t.Errorf("got %q", got)
	}
}

// ファイルがないときはパスを含むエラーになることを確認する
func TestLoad_ファイルがなければエラー(t *testing.T) {
	path := filepath.Join(t.TempDir(), "none.txt")
	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), path) {
		t.Errorf("err = %v", err)
	}
}

// 既定のパスが ~/.config/aimai/words.txt であることを確認する
func TestDefaultPath_ホーム配下のconfig(t *testing.T) {
	t.Setenv("HOME", "/home/test")
	got, err := DefaultPath()
	if err != nil {
		t.Fatal(err)
	}
	if got != "/home/test/.config/aimai/words.txt" {
		t.Errorf("got %q", got)
	}
}

// ファイルがなければディレクトリごと作り、権限を 600 にすることを確認する
func TestEnsure_なければ600で作る(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a", "b", "words.txt")
	if err := Ensure(path); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("perm = %v", info.Mode().Perm())
	}
}

// ファイルがあれば内容を変えないことを確認する
func TestEnsure_既存の内容は残す(t *testing.T) {
	path := filepath.Join(t.TempDir(), "words.txt")
	if err := os.WriteFile(path, []byte("青空商事\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Ensure(path); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	if string(b) != "青空商事\n" {
		t.Errorf("got %q", b)
	}
}
