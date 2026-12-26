package cmd

import (
	"os"
	"time"

	"golang.org/x/term"

	"github.com/yyYank/aimai/internal/splash"
)

// playSplash は起動前のスプラッシュを出す処理。テストで差し替える
var playSplash = defaultSplash

// defaultSplash は、標準エラーが端末のときだけスプラッシュを出す。
func defaultSplash(words int, name string) {
	if !term.IsTerminal(int(os.Stderr.Fd())) {
		return
	}
	splash.Play(os.Stderr, words, name, time.Sleep)
}
