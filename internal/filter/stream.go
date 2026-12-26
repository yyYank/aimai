package filter

import (
	"bytes"
	"unicode/utf8"
)

// backspace は CLI に1文字消させるキー（DEL）
const backspace = 0x7f

// 貼り付けの始まりと終わりの合図（bracketed paste）
var (
	pasteStart = []byte("\x1b[200~")
	pasteEnd   = []byte("\x1b[201~")
)

// escState はエスケープシーケンスのどこまで読んだか
type escState int

const (
	escNone  escState = iota // エスケープシーケンスの外
	escStart                 // ESC を読んだ
	escCSI                   // ESC [ の後。終端の文字まで続く
	escSS3                   // ESC O の後。次の1文字で終わる
)

// Stream は端末からの入力を塊ごとに受け取り、塊をまたいでそろった登録語も消す。
// CLI の入力欄にあるはずの行末（tail）を覚えておき、行末が登録語になったら消す。
type Stream struct {
	f    *Filter
	tail []byte   // CLI の入力欄の行末として送った文字
	esc  escState // 塊をまたぐエスケープシーケンスの途中か
	seq  []byte   // 読んでいる途中のエスケープシーケンス

	pasting bool   // 貼り付けの途中か
	paste   []byte // 終わりの合図までに届いた貼り付けの中身
}

// NewStream は f を使う Stream を作る。
func NewStream(f *Filter) *Stream {
	return &Stream{f: f}
}

// Process は届いた塊を受け取り、CLI へ送るバイト列を返す。
// 登録語のうち、この塊で届いた部分は送らず、前の塊で送り済みの部分は BackSpace で消す。
func (s *Stream) Process(in []byte) []byte {
	out := make([]byte, 0, len(in))
	pending := 0 // tail の末尾のうち、まだ out にあって送っていないバイト数
	for _, c := range in {
		if s.pasting {
			s.paste = append(s.paste, c)
			if !bytes.HasSuffix(s.paste, pasteEnd) {
				continue
			}
			// 貼り付けの中身はまとめて消してから送る
			body := s.f.Remove(s.paste[:len(s.paste)-len(pasteEnd)])
			out = append(out, body...)
			out = append(out, pasteEnd...)
			s.rememberPasted(body)
			s.pasting, s.paste = false, nil
			pending = 0
			continue
		}
		if s.esc != escNone || c == 0x1b {
			// 矢印キーなどのエスケープシーケンスはそのまま送る。カーソルが動くので記録は捨てる
			out = append(out, c)
			s.advanceEsc(c)
			s.tail = s.tail[:0]
			pending = 0
			continue
		}
		if c == backspace || c == '\b' {
			// BackSpace は CLI にそのまま送り、記録からも1文字消す。
			// これより前の文字は BackSpace より先に送るので、もう取り消せない
			out = append(out, c)
			s.dropLastRune()
			pending = 0
			continue
		}
		if c < 0x20 {
			// Enter や Tab などの制御文字の後は、入力欄の中身が分からなくなるので記録を捨てる
			out = append(out, c)
			s.tail = s.tail[:0]
			pending = 0
			continue
		}
		out = append(out, c)
		s.tail = append(s.tail, c)
		pending++
		n := s.f.suffixMatch(s.tail)
		if n == 0 {
			continue
		}
		unsent := min(n, pending)
		out = out[:len(out)-unsent]
		pending -= unsent
		sent := s.tail[len(s.tail)-n : len(s.tail)-unsent]
		out = append(out, bytes.Repeat([]byte{backspace}, utf8.RuneCount(sent))...)
		s.tail = s.tail[:len(s.tail)-n]
	}
	return out
}

// advanceEsc はエスケープシーケンスの1バイトを読み進める。
// 貼り付けの始まりの合図を読み終えたら、貼り付けの途中に入る。
func (s *Stream) advanceEsc(c byte) {
	s.seq = append(s.seq, c)
	defer func() {
		if s.esc == escNone {
			if bytes.Equal(s.seq, pasteStart) {
				s.pasting = true
			}
			s.seq = s.seq[:0]
		}
	}()
	switch s.esc {
	case escNone:
		s.esc = escStart
	case escStart:
		switch c {
		case '[':
			s.esc = escCSI
		case 'O':
			s.esc = escSS3
		default:
			s.esc = escNone // Alt と1文字の組み合わせ
		}
	case escCSI:
		if c >= 0x40 && c <= 0x7e {
			s.esc = escNone
		}
	case escSS3:
		s.esc = escNone
	}
}

// rememberPasted は、貼り付けた中身の最後の行を行末の記録にする。
func (s *Stream) rememberPasted(body []byte) {
	last := 0
	for i, c := range body {
		if c < 0x20 || c == backspace {
			last = i + 1
		}
	}
	s.tail = append(s.tail[:0], body[last:]...)
}

// dropLastRune は行末の記録から最後の1文字を消す。
func (s *Stream) dropLastRune() {
	if len(s.tail) == 0 {
		return
	}
	_, size := utf8.DecodeLastRune(s.tail)
	s.tail = s.tail[:len(s.tail)-size]
}

// suffixMatch は b の末尾に一致する最も長い登録語のバイト数を返す。なければ 0。
func (f *Filter) suffixMatch(b []byte) int {
	for _, w := range f.words {
		if bytes.HasSuffix(b, w) {
			return len(w)
		}
	}
	return 0
}
