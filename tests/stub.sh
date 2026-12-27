#!/bin/sh
set -eu

case $1 in
get)
	sleep 0.1
	cat "$IMECTL_STUB_DIR/mode"
	;;
set)
	printf '%s' "$2" >"$IMECTL_STUB_DIR/mode"
	printf '%s\n' "$2" >>"$IMECTL_STUB_DIR/calls"
	;;
esac
