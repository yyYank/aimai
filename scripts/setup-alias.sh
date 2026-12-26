#!/bin/sh
# claude と codex を aimai 経由で起動する alias を ~/.zshrc に足す。
# すでに同じ行があれば足さないので、何度実行しても結果は同じ。
# 対象のファイルは ZSHRC で変えられる（例: ZSHRC=~/.bashrc sh scripts/setup-alias.sh）。
set -eu

rc="${ZSHRC:-$HOME/.zshrc}"
touch "$rc"
# 末尾に改行がないと既存の行につながるため、先に改行を補う
if [ -s "$rc" ] && [ "$(tail -c 1 "$rc")" != "" ]; then
	printf '\n' >> "$rc"
fi

for name in claude codex; do
	line="alias $name='aimai $name'"
	if grep -qxF "$line" "$rc"; then
		echo "追加済み: $line"
	else
		printf '%s\n' "$line" >> "$rc"
		echo "追加しました: $line"
	fi
done

echo "反映するには: source $rc"
