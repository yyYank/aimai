package filter

import "testing"

// feed は塊を順に Process に通し、CLI へ送るバイト列をつなげて返す
func feed(s *Stream, chunks ...string) string {
	var out []byte
	for _, c := range chunks {
		out = append(out, s.Process([]byte(c))...)
	}
	return string(out)
}

// 1文字ずつ届いて登録語がそろったら、送り済みの文字数ぶん BackSpace を送ることを確認する
func TestStream_1文字ずつでそろったらBackSpaceで消す(t *testing.T) {
	s := NewStream(New([]string{"秘密"}))
	if got := feed(s, "秘", "密"); got != "秘\x7f" {
		t.Errorf("got %q", got)
	}
}

// BackSpace で消した文字は行末の記録からも消し、その後にそろった登録語を消すことを確認する
func TestStream_BackSpaceで消した文字は記録からも消す(t *testing.T) {
	s := NewStream(New([]string{"秘密"}))
	if got := feed(s, "秘", "X", "\x7f", "密"); got != "秘X\x7f\x7f" {
		t.Errorf("got %q", got)
	}
}

// Enter で行末の記録を捨て、前の行の文字とつなげて消さないことを確認する
func TestStream_Enterで記録を捨てる(t *testing.T) {
	s := NewStream(New([]string{"秘密"}))
	if got := feed(s, "秘", "\r", "\x7f", "密"); got != "秘\r\x7f密" {
		t.Errorf("got %q", got)
	}
}

// 矢印キーなどのエスケープシーケンスは、塊が分かれていても文字として記録しないことを確認する
func TestStream_エスケープシーケンスは記録しない(t *testing.T) {
	s := NewStream(New([]string{"Dx"}))
	if got := feed(s, "\x1b[", "D", "x"); got != "\x1b[Dx" {
		t.Errorf("got %q", got)
	}
}

// 貼り付けが塊に分かれて届いても、終わりの合図まで溜めてまとめて消すことを確認する
func TestStream_分かれた貼り付けはまとめて消す(t *testing.T) {
	s := NewStream(New([]string{"青空商事"}))
	got := feed(s, "\x1b[200~青空", "商事です\x1b[201~")
	if got != "\x1b[200~です\x1b[201~" {
		t.Errorf("got %q", got)
	}
}
