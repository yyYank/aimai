// Package cmd は aimai のコマンドを定義する。
package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"

	"github.com/spf13/cobra"

	"github.com/yyYank/aimai/internal/filter"
	"github.com/yyYank/aimai/internal/ptyproxy"
	"github.com/yyYank/aimai/internal/words"
)

// agents は aimai から起動できる公式 CLI の名前
var agents = []string{"claude", "codex"}

// run は公式 CLI を起動する処理。テストで差し替える
var run = runAgent

// exitCodeError は公式 CLI の終了コードを aimai の終了コードとして返すための値
type exitCodeError struct{ code int }

func (e exitCodeError) Error() string { return fmt.Sprintf("exit status %d", e.code) }

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "aimai",
		Short:         "Claude Code と Codex CLI の端末入力から、登録した文字列を取り除く",
		SilenceErrors: true,
		SilenceUsage:  true,
		Args:          cobra.NoArgs,
	}
	root.CompletionOptions.DisableDefaultCmd = true
	for _, name := range agents {
		root.AddCommand(newAgentCmd(name))
	}
	root.AddCommand(newEditCmd())
	root.AddCommand(newAliasCmd())
	return root
}

func newAgentCmd(name string) *cobra.Command {
	return &cobra.Command{
		Use:   name + " [引数...]",
		Short: name + " を起動し、端末入力から登録語を取り除く",
		// 後ろの引数はフラグも含めてそのまま公式 CLI へ渡す
		DisableFlagParsing: true,
		RunE: func(c *cobra.Command, args []string) error {
			path, err := words.DefaultPath()
			if err != nil {
				return err
			}
			code, err := run(name, args, path)
			if err != nil {
				return err
			}
			if code != 0 {
				return exitCodeError{code: code}
			}
			return nil
		},
	}
}

// runAgent は登録語を読み込み、name の CLI を PTY 越しに起動する。
// 登録語ファイルがなければ、先に edit と同じようにエディタで開く。
func runAgent(name string, args []string, wordsPath string) (int, error) {
	if _, err := os.Stat(wordsPath); errors.Is(err, fs.ErrNotExist) {
		if err := editWords(os.Getenv("EDITOR"), wordsPath); err != nil {
			return 0, err
		}
	}
	ws, err := words.Load(wordsPath)
	if err != nil {
		return 0, err
	}
	playSplash(len(ws), name)
	c := exec.Command(name, args...)
	return ptyproxy.Run(c, os.Stdin, os.Stdout, filter.New(ws))
}

// Execute はルートコマンドを実行し、公式 CLI の終了コードで終了する。
func Execute() {
	err := newRootCmd().Execute()
	var ec exitCodeError
	if errors.As(err, &ec) {
		os.Exit(ec.code)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "aimai:", err)
		os.Exit(1)
	}
}
