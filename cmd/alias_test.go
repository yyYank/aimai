package cmd

import (
	"bytes"
	"testing"
)

// alias は claude と codex を aimai 経由にする alias の行だけを表示することを確認する
func TestAlias_aliasの行を表示する(t *testing.T) {
	root := newRootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"alias"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	want := "alias claude='aimai claude'\nalias codex='aimai codex'\n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}
