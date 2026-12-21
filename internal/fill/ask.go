package fill

import (
	"fmt"
	"slices"
	"strings"

	"github.com/codeonym-oss/envcharter/internal/contract"
)

// Slot is one placeholder waiting for a person's answer.
type Slot struct {
	File *File
	Want *contract.Entry
	Have *contract.Entry
}

// Question is one thing to ask, and every slot its answer goes into.
type Question struct {
	Label, Hint string
	Secret      bool
	Slots       []Slot
}

// Questions groups the open placeholders: a user-supplied key by its name, the
// others by their hint. One hostname used in six places is asked once.
func Questions(files []*File) []*Question {
	var out []*Question
	index := map[string]*Question{}
	for _, f := range files {
		for _, e := range f.Spec.Entries {
			have := f.Env.Get(e.Key)
			if have == nil || !have.HasToken() || e.Directive.SameAs != "" || len(e.Directive.Errors) > 0 || f.Spec.Get(e.Key) != e {
				continue
			}
			hint := contract.TokenRE.FindStringSubmatch(have.Value)[1]
			label := hint
			if e.Directive.UserSupplied || hint == "" {
				label = e.Key
			}
			id := fmt.Sprint(e.Directive.UserSupplied, label, "\x00", hint)
			q := index[id]
			if q == nil {
				q = &Question{Label: label, Hint: hint, Secret: e.Directive.UserSupplied}
				index[id] = q
				out = append(out, q)
			}
			q.Slots = append(q.Slots, Slot{f, e, have})
		}
	}
	return out
}

// Problems says why an answer is not acceptable, for every slot it goes into.
func (q *Question) Problems(answer string) []string {
	var out []string
	add := func(msg string) {
		if msg != "" && !slices.Contains(out, msg) {
			out = append(out, msg)
		}
	}
	if contract.TokenRE.MatchString(answer) {
		return []string{"that is still a placeholder"}
	}
	for _, s := range q.Slots {
		if s.Have.Embedded() {
			if strings.ContainsAny(answer, " \t") {
				add("no spaces: the answer goes inside a larger value")
			}
			add(repeats(s.Have.Value, answer))
		}
		value := Render(s.Have.Value, answer)
		if _, err := contract.Encode(value); err != nil {
			add(err.Error())
		}
		for _, c := range s.Want.Directive.CheckValue(value) {
			add(s.Want.Key + " " + c.Detail)
		}
	}
	return out
}

// repeats catches an answer that includes text already around the placeholder,
// such as https://example.com for https://<CHANGE_ME:hostname>.
func repeats(template, answer string) string {
	const delimiters = ":/@?#=&"
	m := contract.TokenRE.FindStringIndex(template)
	before, after := template[:m[0]], template[m[1]:]
	for n := min(len(before), len(answer)); n > 0; n-- {
		if head := answer[:n]; strings.HasSuffix(before, head) && strings.ContainsAny(head, delimiters) {
			return fmt.Sprintf("leave out the leading %q: the spec already has it", head)
		}
	}
	for n := min(len(after), len(answer)); n > 0; n-- {
		if tail := answer[len(answer)-n:]; strings.HasPrefix(after, tail) && strings.ContainsAny(tail, delimiters) {
			return fmt.Sprintf("leave out the trailing %q: the spec already has it", tail)
		}
	}
	return ""
}

// Answer writes an accepted answer into every slot.
func (q *Question) Answer(answer string) error {
	for _, s := range q.Slots {
		if err := s.File.Set(s.Want.Key, Render(s.Have.Value, answer)); err != nil {
			return err
		}
	}
	return nil
}
