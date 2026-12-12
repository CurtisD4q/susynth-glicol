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

// MixOut is code as it plays beside a set being mixed in, the code
// beside: each chain's name, and each ~reference to one, starts with
// OldPrefix, and the comments that name a plug-in say the new names. Its
// tempo and move comments are left out: the new set has the tempo, and the
// moves were made once.
//
// A seq can only name a chain of one letter (~a), so a chain of one letter
// is given another letter instead, one neither set uses.
func MixOut(code, beside string) string {
	names := map[string]bool{}
	taken := map[string]bool{}
	for _, c := range Chains(code) {
		names[strings.TrimPrefix(c.Name, "~")] = true
		taken[c.Name] = true
	}
	for _, c := range Chains(beside) {
		taken[c.Name] = true
	}
	letters := map[string]string{} // ~a: the letter it plays as
	free := 'a'
	rename := func(name string) string {
		n, ref := strings.CutPrefix(name, "~")
		if !ref {
			return OldPrefix + name
		}
		if len(n) != 1 {
			return "~" + OldPrefix + n
		}
		if l, ok := letters[n]; ok {
			return l
		}
		for ; free <= 'z'; free++ {
			if l := "~" + string(free); !taken[l] {
				taken[l], letters[n] = true, l
				return l
			}
		}
		letters[n] = name // all 26 taken: it keeps its name
		return name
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
