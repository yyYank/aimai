package cmd

import (
	"errors"
	"os"
	"os/exec"

	"github.com/spf13/cobra"

	"github.com/yyYank/aimai/internal/words"
)

func newEditCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "edit",
		Short: "登録語ファイルを $EDITOR で開く。なければ作る",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, args []string) error {
			path, err := words.DefaultPath()
			if err != nil {
				return err
			}
			return editWords(os.Getenv("EDITOR"), path)
		},
	}
}

// editWords は path を editor で開く。editor は "code -w" のような引数付きでもよい。
func editWords(editor, path string) error {
	if editor == "" {
		return errors.New("$EDITOR が設定されていません")
	}
	if err := words.Ensure(path); err != nil {
		return err
	}
	c := exec.Command("sh", "-c", editor+` "$1"`, "sh", path)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c.Run()
}
