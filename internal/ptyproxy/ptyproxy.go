// Package ptyproxy は疑似端末（PTY）越しに子プロセスを動かし、入力だけをフィルターして中継する。
package ptyproxy

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/creack/pty"
	"golang.org/x/term"

	"github.com/yyYank/aimai/internal/filter"
)

// outputDrainTimeout は子プロセスの終了後に残りの出力を待つ上限
const outputDrainTimeout = time.Second

// Run は cmd を PTY 上で起動し、stdin を f で除去して渡し、出力は stdout へそのまま中継する。
// 子プロセスの終了コードを返す。stdin が端末なら raw モードにし、端末サイズの変更も伝える。
func Run(cmd *exec.Cmd, stdin io.Reader, stdout io.Writer, f *filter.Filter) (int, error) {
	ptmx, err := pty.Start(cmd)
	if err != nil {
		return 0, err
	}
	defer ptmx.Close()

	if in, ok := stdin.(*os.File); ok && term.IsTerminal(int(in.Fd())) {
		stopResize := forwardResize(in, ptmx)
		defer stopResize()
		old, err := term.MakeRaw(int(in.Fd()))
		if err != nil {
			return 0, err
		}
		defer term.Restore(int(in.Fd()), old)
	}

	go copyFiltered(ptmx, stdin, f)

	outDone := make(chan struct{})
	go func() {
		// 子プロセスが終わると読み取りは EIO などで止まる。中継の終わりとして扱う
		_, _ = io.Copy(stdout, ptmx)
		close(outDone)
	}()

	waitErr := cmd.Wait()
	// 孫プロセスが PTY を開いたままだと読み取りが終わらないため、待つ時間に上限を設ける
	select {
	case <-outDone:
	case <-time.After(outputDrainTimeout):
	}

	var exitErr *exec.ExitError
	if errors.As(waitErr, &exitErr) {
		return exitErr.ExitCode(), nil
	}
	if waitErr != nil {
		return 0, waitErr
	}
	return 0, nil
}

// copyFiltered は src から読んだ入力から登録語を除いて dst へ書く。
// 塊をまたいでそろった登録語は、BackSpace を送って CLI の入力欄から消す。
func copyFiltered(dst io.Writer, src io.Reader, f *filter.Filter) {
	stream := filter.NewStream(f)
	buf := make([]byte, 32*1024)
	for {
		n, err := src.Read(buf)
		if n > 0 {
			if _, werr := dst.Write(stream.Process(buf[:n])); werr != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}

// forwardResize は端末サイズを PTY に合わせ、SIGWINCH のたびに伝える。
func forwardResize(in *os.File, ptmx *os.File) func() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGWINCH)
	go func() {
		for range ch {
			_ = pty.InheritSize(in, ptmx)
		}
	}()
	ch <- syscall.SIGWINCH
	return func() {
		signal.Stop(ch)
		close(ch)
	}
}
