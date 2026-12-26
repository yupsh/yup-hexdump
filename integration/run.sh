#!/bin/sh
# Integration checks for yup-hexdump, run inside a Debian image with util-linux
# hexdump (bsdextrautils) installed, so its output can be checked against the
# real `hexdump` reference.
#
# parity INPUT ARGS...       — yup-hexdump must produce byte-identical output to
#                              util-linux `hexdump` for the given stdin + args.
set -o errexit -o nounset

fails=0

parity() {
  in=$1
  shift
  ours=$(printf '%b' "$in" | yup-hexdump "$@" 2>/dev/null || true)
  ref=$(printf '%b' "$in" | hexdump "$@" 2>/dev/null || true)
  if [ "$ours" = "$ref" ]; then
    printf 'ok    parity  hexdump %s\n' "$*"
  else
    printf 'FAIL  parity  hexdump %s\n        ref:  %s\n        ours: %s\n' "$*" "$ref" "$ours"
    fails=$((fails + 1))
  fi
}

# Empty input: no output.
parity ''
parity '' -C

# Default mode: words of two bytes, then the length.
parity 'abc\n'
parity 'Hi\nok\n'
parity 'The quick brown fox jumps\n'

# Canonical mode (-C): one offset for the whole input, rows of 16 bytes.
parity 'Hi\n' -C
parity 'Hello, World\n' -C
parity 'abc\nxyz\n' -C
parity '0123456789abcdef\n' -C
parity 'The quick brown fox jumps\n' -C
# A byte that is not printable is a dot in the text column.
parity 'A\0000B\0177\n' -C

if [ "$fails" -ne 0 ]; then
  printf '\n%s check(s) failed\n' "$fails"
  exit 1
fi
printf '\nall checks passed\n'
