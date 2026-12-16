package main

import "bytes"

// dartIsPart says whether a Dart file is a part of a library (its first directive is `part of`). A part can have no other directive, so the
// import that benchcmp puts in front of the files of a program is not written to it.
//
// The `part of` is looked for after a BOM, whitespace, `//` comments and block comments (the generated code starts with a comment such as
// "// Code generated ... DO NOT EDIT."). Dart block comments nest, so `/* a /* b */ c */` is one comment; a regexp cannot count the depth.
// A block comment that is not closed makes the file not a part.
func dartIsPart(src []byte) bool {
	s := bytes.TrimPrefix(src, []byte("\xef\xbb\xbf"))
	for len(s) > 0 {
		switch {
		case isDartSpace(s[0]):
			s = s[1:]
		case bytes.HasPrefix(s, []byte("//")):
			i := bytes.IndexByte(s, '\n')
			if i < 0 {
				return false
			}
			s = s[i+1:]
		case bytes.HasPrefix(s, []byte("/*")):
			depth := 0
			i := 0
			for i < len(s) {
				if bytes.HasPrefix(s[i:], []byte("/*")) {
					depth++
					i += 2
				} else if bytes.HasPrefix(s[i:], []byte("*/")) {
					depth--
					i += 2
					if depth == 0 {
						break
					}
				} else {
					i++
				}
			}
			if depth != 0 {
				return false
			}
			s = s[i:]
		default:
			return dartWordsPartOf(s)
		}
	}
	return false
}

func isDartSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\f' || c == '\r'
}

func isDartWordByte(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// dartWordsPartOf says whether s starts with the words `part` and `of`, separated by whitespace.
func dartWordsPartOf(s []byte) bool {
	if !bytes.HasPrefix(s, []byte("part")) {
		return false
	}
	s = s[4:]
	n := 0
	for n < len(s) && isDartSpace(s[n]) {
		n++
	}
	if n == 0 {
		return false
	}
	s = s[n:]
	return bytes.HasPrefix(s, []byte("of")) && (len(s) == 2 || !isDartWordByte(s[2]))
}
