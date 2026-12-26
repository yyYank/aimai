// Package filter は登録語を入力から取り除く。
package filter

import (
	"bytes"
	"sort"
)

// Filter は登録語を文字どおりに照合して取り除く。
type Filter struct {
	words [][]byte // 長い順
}

// New は登録語から Filter を作る。空文字列は無視する。
func New(ws []string) *Filter {
	f := &Filter{}
	for _, w := range ws {
		if w != "" {
			f.words = append(f.words, []byte(w))
		}
	}
	sort.SliceStable(f.words, func(i, j int) bool {
		return len(f.words[i]) > len(f.words[j])
	})
	return f
}

// Remove は先頭から走査し、各位置で一致する最も長い登録語を取り除く。
func (f *Filter) Remove(in []byte) []byte {
	if len(f.words) == 0 {
		return in
	}
	out := make([]byte, 0, len(in))
	for i := 0; i < len(in); {
		if n := f.matchAt(in[i:]); n > 0 {
			i += n
			continue
		}
		out = append(out, in[i])
		i++
	}
	return out
}

func (f *Filter) matchAt(b []byte) int {
	for _, w := range f.words {
		if bytes.HasPrefix(b, w) {
			return len(w)
		}
	}
	return 0
}
