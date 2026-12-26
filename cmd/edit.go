package cmd

import (
	"os"
	"os/exec"

	"github.com/spf13/cobra"

	"github.com/yyYank/aimai/internal/words"
)

func newEditCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "edit",
		Short: "登録語ファイルを $EDITOR（未設定なら vi）で開く。なければ作る",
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

// defaultEditor は $EDITOR が未設定のときに使うエディタ
const defaultEditor = "vi"

// editWords は path を editor で開く。editor は "code -w" のような引数付きでもよく、空なら vi を使う。
func editWords(editor, path string) error {
	if editor == "" {
		editor = defaultEditor
	}
	if err := words.Ensure(path); err != nil {
		return err
	}
	c := exec.Command("sh", "-c", editor+` "$1"`, "sh", path)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c.Run()
}
