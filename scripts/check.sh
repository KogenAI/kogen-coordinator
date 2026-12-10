#!/bin/sh

work=$(mktemp -d) || exit 1
trap 'rm -rf "$work"' 0
trap 'exit 1' HUP INT TERM
: > "$work/summary"
status=0

while IFS= read -r command <&3 || [ -n "$command" ]; do
    case "$command" in
        *[![:space:]]*) ;;
        *) continue ;;
    esac
    if sh -c "$command" > "$work/output" 2>&1; then
        printf 'PASS %s\n' "$command" >> "$work/summary"
    else
        status=1
        printf '== FAIL %s\n' "$command"
        cat "$work/output"
        if [ -n "$(tail -c 1 "$work/output")" ]; then
            printf '\n'
        fi
        printf 'FAIL %s\n' "$command" >> "$work/summary"
    fi
done 3< "$1"

printf 'check summary:\n'
cat "$work/summary"
exit "$status"
