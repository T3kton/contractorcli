package cmd

/*
Copyright © 2020 Peter Howe <pnhowe@gmail.com>

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

import (
	"strings"
	"unicode"
)

// splitArgs splits a line entered in the interactive shell into arguments, following the basic
// quoting rules of a POSIX shell: single quotes keep everything as is, double quotes allow \" and \\,
// and outside of quotes a backslash escapes the next character.
// A quote that is not closed extends to the end of the line.
func splitArgs(line string) []string {
	args := []string{}
	var arg strings.Builder
	inArg := false // also true for an empty quoted argument
	escaped := false
	var quote rune

	for _, r := range line {
		switch {
		case escaped:
			if quote == '"' && r != '"' && r != '\\' {
				arg.WriteRune('\\')
			}
			arg.WriteRune(r)
			escaped = false
		case r == '\\' && quote != '\'':
			escaped = true
			inArg = true
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				arg.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote = r
			inArg = true
		case unicode.IsSpace(r):
			if inArg {
				args = append(args, arg.String())
				arg.Reset()
				inArg = false
			}
		default:
			arg.WriteRune(r)
			inArg = true
		}
	}

	if escaped {
		arg.WriteRune('\\')
	}
	if inArg {
		args = append(args, arg.String())
	}

	return args
}
