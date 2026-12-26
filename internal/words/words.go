// Package words は除去する文字列の設定ファイルを読み込む。
package words

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Parse は1行に1語として読む。空白だけの行は無視し、それ以外は文字どおり残す。
func Parse(r io.Reader) ([]string, error) {
	var ws []string
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSuffix(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		ws = append(ws, line)
	}
	return ws, sc.Err()
}

// Load は path の設定ファイルを読む。
func Load(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("設定ファイルを開けません: %s: %w", path, err)
	}
	defer f.Close()
	ws, err := Parse(f)
	if err != nil {
		return nil, fmt.Errorf("設定ファイルを読めません: %s: %w", path, err)
	}
	return ws, nil
}

// DefaultPath は ~/.config/aimai/words.txt を返す。
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "aimai", "words.txt"), nil
}

// Ensure は path がなければ、ディレクトリを 700、ファイルを 600 で作る。あれば何もしない。
func Ensure(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_RDONLY|os.O_CREATE, 0o600)
	if err != nil {
		return fmt.Errorf("設定ファイルを作れません: %s: %w", path, err)
	}
	return f.Close()
}
