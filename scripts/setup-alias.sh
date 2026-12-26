#!/bin/sh
# claude と codex を aimai 経由で起動する alias をシェルの設定ファイルに足す。
# $SHELL が zsh なら ~/.zshrc、bash なら ~/.bashrc に足す。他のシェルでは何も書き込まない。
# すでに同じ行があれば足さないので、何度実行しても結果は同じ。
# 対象のファイルは AIMAI_RC で変えられる（例: AIMAI_RC=~/.bash_profile sh scripts/setup-alias.sh）。
set -eu

if [ -n "${AIMAI_RC:-}" ]; then
	rc="$AIMAI_RC"
else
	case "$(basename "${SHELL:-}")" in
	zsh) rc="$HOME/.zshrc" ;;
	bash) rc="$HOME/.bashrc" ;;
	*)
		echo "対応していないシェルです: ${SHELL:-（不明）}" >&2
		echo "次の2行をシェルの設定ファイルに手で足すか、AIMAI_RC で対象のファイルを指定してください。" >&2
		echo "  alias claude='aimai claude'" >&2
		echo "  alias codex='aimai codex'" >&2
		exit 1
		;;
	esac
fi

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
