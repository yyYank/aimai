// Package splash は aimai の起動時に出すスプラッシュを描く。
package splash

import (
	"fmt"
	"io"
	"strings"
	"time"
)

// rows はロゴの行数
const rows = 5

// logo はロゴに並べる文字。3文字目の M を伏せる
const logo = "AIMAI"

// maskedIndex は伏せる文字の位置
const maskedIndex = 2

// glyphs は5行の文字。各行は同じ幅にそろえる
var glyphs = map[rune][rows]string{
	'A': {
		" █████  ",
		"██   ██ ",
		"███████ ",
		"██   ██ ",
		"██   ██ ",
	},
	'I': {
		"██ ",
		"██ ",
		"██ ",
		"██ ",
		"██ ",
	},
	'M': {
		"███    ███ ",
		"████  ████ ",
		"██ ████ ██ ",
		"██  ██  ██ ",
		"██      ██ ",
	},
}

type rgb struct{ r, g, b int }

// アンバーの範囲だけで変化をつける
var (
	from = rgb{0xff, 0x7a, 0x00} // 濃い橙
	to   = rgb{0xff, 0xd0, 0x00} // 黄色寄りのアンバー
	mask = rgb{0x7a, 0x52, 0x00} // 伏せ字（暗いアンバー）
	scan = rgb{0xff, 0xe0, 0xa0} // 走査線（明るいアンバー）
	dim  = rgb{0xa8, 0x72, 0x00} // 説明の文字
)

func paint(c rgb, s string) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm%s\x1b[0m", c.r, c.g, c.b, s)
}

func lerp(a, b rgb, t float64) rgb {
	f := func(x, y int) int { return x + int(float64(y-x)*t) }
	return rgb{f(a.r, b.r), f(a.g, b.g), f(a.b, b.b)}
}

func logoWidth() int {
	w := 0
	for _, r := range logo {
		w += len([]rune(glyphs[r][0]))
	}
	return w
}

// Frame はロゴの1コマを描く。M は maskedRows 行目の手前までを伏せ字にし、scanRow 行目を走査線にする。
func Frame(maskedRows, scanRow int) []string {
	width := logoWidth()
	lines := make([]string, rows)
	for row := 0; row < rows; row++ {
		var b strings.Builder
		b.WriteString("  ")
		col := 0
		for i, r := range logo {
			isMasked := i == maskedIndex
			for _, ch := range glyphs[r][row] {
				t := float64(col) / float64(width-1)
				col++
				switch {
				case ch == ' ':
					b.WriteRune(' ')
				case isMasked && row == scanRow:
					b.WriteString(paint(scan, "▀"))
				case isMasked && row < maskedRows:
					b.WriteString(paint(mask, "▒"))
				default:
					b.WriteString(paint(lerp(from, to, t), string(ch)))
				}
			}
		}
		lines[row] = b.String()
	}
	return lines
}

// 1コマごとの待ち時間
const (
	firstPause = 150 * time.Millisecond
	scanPause  = 70 * time.Millisecond
)

// Play はスプラッシュを w に書く。走査線が M を上から下へなぞり、なぞった行を伏せ字にする。
// 待つ処理は sleep で受け取る（本番では time.Sleep）。
func Play(w io.Writer, words int, cli string, sleep func(time.Duration)) {
	fmt.Fprintln(w)
	draw(w, Frame(0, -1), false)
	sleep(firstPause)
	for row := 0; row < rows; row++ {
		draw(w, Frame(row, row), true)
		sleep(scanPause)
	}
	draw(w, Frame(rows, -1), true)
	fmt.Fprintf(w, "\n  %s %s %s %s\n\n",
		paint(dim, "masking"),
		paint(to, fmt.Sprint(words)),
		paint(dim, "words →"),
		paint(from, cli))
}

// draw は lines を書く。redraw なら、前のコマの上に重ねて書く。
func draw(w io.Writer, lines []string, redraw bool) {
	if redraw {
		fmt.Fprintf(w, "\x1b[%dA", len(lines))
	}
	for _, l := range lines {
		fmt.Fprintf(w, "\r\x1b[2K%s\n", l)
	}
}
