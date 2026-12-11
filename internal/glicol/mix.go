package glicol

import (
	"regexp"
	"strings"
)

// OldPrefix starts the names of a set's chains while another set is mixed
// in beside it (MixOut): Glicol has one set of names, so the set going out
// gives way.
const OldPrefix = "mixedout_"

var refName = regexp.MustCompile(`~([a-z][a-z0-9_]*)`)

// MixOut is code as it plays beside a set being mixed in: each chain's
// name, and each ~reference to one, starts with OldPrefix, and the comments
// that name a plug-in say the new names. Its tempo and move comments are
// left out: the new set has the tempo, and the moves were made once.
func MixOut(code string) string {
	names := map[string]bool{}
	for _, c := range Chains(code) {
		names[strings.TrimPrefix(c.Name, "~")] = true
	}
	var out []string
	for _, line := range strings.Split(code, "\n") {
		switch {
		case bpmLine.MatchString(line), moveLine.MatchString(line):
			continue
		case plugLine.MatchString(line):
			m := plugLine.FindStringSubmatchIndex(line)
			name := line[m[2]:m[3]]
			if names[strings.TrimPrefix(name, "~")] {
				line = line[:m[2]] + rename(name) + line[m[3]:]
			}
			out = append(out, line)
			continue
		case strings.HasPrefix(strings.TrimSpace(line), "//"):
			out = append(out, line)
			continue
		}
		body, comment := line, ""
		if i := strings.Index(line, "//"); i >= 0 {
			body, comment = line[:i], line[i:]
		}
		if m := chainStart.FindStringSubmatchIndex(body); m != nil {
			body = body[:m[2]] + rename(body[m[2]:m[3]]) + body[m[3]:]
		}
		body = refName.ReplaceAllStringFunc(body, func(r string) string {
			if names[r[1:]] {
				return rename(r)
			}
			return r // ~input, and a name this code does not have
		})
		out = append(out, body+comment)
	}
	return strings.Join(out, "\n")
}

func rename(name string) string {
	if n, ok := strings.CutPrefix(name, "~"); ok {
		return "~" + OldPrefix + n
	}
	return OldPrefix + name
}
