#!/bin/sh

find_reflect() {
	echo reflect checker
	ENV_CEL_PROGRAM='{
		"ok": "reflect" != path_txt,
		"pos": path_pos,
		"end": 0,
		"category": "reflect checker",
		"message": "reflect usage found",
		"url":""
	}' ./cmd/import-checker-cel/import-checker-cel \
		-json \
		./... |
		jq
}

find_os() {
	echo os checker
	ENV_CEL_PROGRAM='{
		"ok": "os" != path_txt,
		"pos": path_pos,
		"end": 0,
		"category": "os checker",
		"message": "os usage found",
		"url":""
	}' ./cmd/import-checker-cel/import-checker-cel \
		./...
}

find_unsafe() {
	echo unsafe checker
	ENV_CEL_PROGRAM='{
		"ok": "unsafe" != path_txt,
		"pos": path_pos,
		"end": 0,
		"category": "unsafe checker",
		"message": "unsafe usage found",
		"url":""
	}' ./cmd/import-checker-cel/import-checker-cel \
		-json \
		./... |
		jq
}

find_reflect
echo

find_os
echo

find_unsafe
echo
