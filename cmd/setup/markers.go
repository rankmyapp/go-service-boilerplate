package main

import (
	"bytes"
	"fmt"
	"regexp"
)

var markerRe = regexp.MustCompile(`^\s*(//|#|<!--)\s*setup:(begin|end)\s+(\S+)\s*(?:-->)?\s*$`)

// stripMarkers removes setup blocks. For modules in drop, the whole block
// (markers included) goes away; for kept modules only the marker lines go
// (except the "setup" block, see below).
// Only markers written with prefix ("//", "#" or "<!--") are considered. Unbalanced
// or nested markers are an error naming the line.
func stripMarkers(src []byte, drop map[string]bool, prefix string) ([]byte, error) {
	lines := bytes.SplitAfter(src, []byte("\n"))
	var out bytes.Buffer
	open := ""
	openLine := 0

	for i, line := range lines {
		m := markerRe.FindSubmatch(bytes.TrimRight(line, "\r\n"))
		if m == nil || string(m[1]) != prefix {
			if open == "" || !drop[open] {
				out.Write(line)
			}
			continue
		}
		kind, mod := string(m[2]), string(m[3])
		// The "setup" block is removed only by the final pass: until then its
		// markers stay so that pass can still find it.
		if mod == setupModule && !drop[setupModule] {
			out.Write(line)
		}
		switch {
		case kind == "begin" && open != "":
			return nil, fmt.Errorf(
				"%d: unbalanced setup marker %s (block %s opened at line %d is not closed)",
				i+1,
				mod,
				open,
				openLine,
			)
		case kind == "begin":
			open, openLine = mod, i+1
		case kind == "end" && open != mod:
			return nil, fmt.Errorf("%d: unbalanced setup marker %s", i+1, mod)
		default:
			open = ""
		}
	}
	if open != "" {
		return nil, fmt.Errorf("%d: unbalanced setup marker %s (no end)", openLine, open)
	}
	return out.Bytes(), nil
}
