package filter

import "testing"

// README の例どおりに、複数の登録語をまとめて除去することを確認する
func TestRemove_READMEの例(t *testing.T) {
	f := New([]string{"青空商事向けの", "青空商事", "クソったれの", "Project Orion"})
	in := "青空商事向けのクソったれの認証処理を直して。ログイン直後に画面が固まる。"
	want := "認証処理を直して。ログイン直後に画面が固まる。"
	if got := string(f.Remove([]byte(in))); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// 文中の一部でも一致すれば除去することを確認する
func TestRemove_部分一致で除去する(t *testing.T) {
	f := New([]string{"青空商事"})
	if got := string(f.Remove([]byte("青空商事/契約書.md"))); got != "/契約書.md" {
		t.Errorf("got %q", got)
	}
}

// 同じ位置で複数の語が一致するときは長い語を優先することを確認する
func TestRemove_長い語を優先する(t *testing.T) {
	f := New([]string{"青空商事", "青空商事向けの"})
	if got := string(f.Remove([]byte("青空商事向けの件"))); got != "件" {
		t.Errorf("got %q", got)
	}
}

// 正規表現として解釈せず文字どおり扱うことを確認する
func TestRemove_記号は文字どおり(t *testing.T) {
	f := New([]string{"a.c*"})
	if got := string(f.Remove([]byte("abc a.c* x"))); got != "abc  x" {
		t.Errorf("got %q", got)
	}
}

// 大文字と小文字、全角と半角を区別することを確認する
func TestRemove_大文字小文字と全角半角を区別する(t *testing.T) {
	f := New([]string{"Orion"})
	in := "orion ＯＲＩＯＮ Orion"
	if got := string(f.Remove([]byte(in))); got != "orion ＯＲＩＯＮ " {
		t.Errorf("got %q", got)
	}
}

// 制御シーケンスなど登録語以外のバイト列はそのまま残すことを確認する
func TestRemove_一致しないバイト列は変えない(t *testing.T) {
	f := New([]string{"秘密"})
	in := []byte("\x1b[200~秘密\x1b[201~\r\x03")
	want := "\x1b[200~\x1b[201~\r\x03"
	if got := string(f.Remove(in)); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// 登録語がなければ入力をそのまま返すことを確認する
func TestRemove_登録語なし(t *testing.T) {
	f := New(nil)
	if got := string(f.Remove([]byte("abc"))); got != "abc" {
		t.Errorf("got %q", got)
	}
}
