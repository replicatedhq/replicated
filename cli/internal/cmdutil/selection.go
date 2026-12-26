package cmdutil

import (
	"fmt"
	"slices"
	"strings"

	"github.com/replicatedhq/replicated/pkg/types"
)

type Target struct {
	ID, Name string
	Tags     []types.Tag
}

type Selection struct {
	Args, Names, Tags []string
	All               bool
}

// Resolve validates the entire selection before the caller can mutate anything.
// A direct ID lookup takes precedence over names. Only a missing ID permits
// name resolution, and a list is fetched at most once.
func (s Selection) Resolve(kind string, lookup func(string) (bool, error), list func() ([]Target, error)) ([]string, error) {
	modes := 0
	for _, used := range []bool{s.All, len(s.Args) > 0, len(s.Names) > 0, len(s.Tags) > 0} {
		if used {
			modes++
		}
	}
	if modes != 1 {
		return nil, fmt.Errorf("specify exactly one of ID_OR_NAME arguments, --all, --name or --tag")
	}
	for _, values := range [][]string{s.Args, s.Names} {
		for _, v := range values {
			if strings.TrimSpace(v) == "" {
				return nil, fmt.Errorf("empty %s selector", kind)
			}
		}
	}
	tags, err := ParseTags(s.Tags)
	if err != nil {
		return nil, err
	}
	for _, tag := range tags {
		if strings.TrimSpace(tag.Key) == "" {
			return nil, fmt.Errorf("empty tag key")
		}
	}
	ids := []string{}
	seen := map[string]bool{}
	add := func(id string) error {
		if !validTargetID(id) {
			return fmt.Errorf("invalid %s ID %q", kind, id)
		}
		if !seen[id] {
			ids = append(ids, id)
			seen[id] = true
		}
		return nil
	}
	var targets []Target
	loaded := false
	load := func() error {
		if !loaded {
			var err error
			targets, err = list()
			if err != nil {
				return fmt.Errorf("list %s: %w", kind, err)
			}
			loaded = true
		}
		return nil
	}
	for _, arg := range s.Args {
		if validTargetID(arg) {
			found, err := lookup(arg)
			if err != nil {
				return nil, fmt.Errorf("resolve %s %q: %w", kind, arg, err)
			}
			if found {
				if err := add(arg); err != nil {
					return nil, err
				}
				continue
			}
		}
		if err := load(); err != nil {
			return nil, err
		}
		found := false
		for _, t := range targets {
			if t.Name == arg {
				found = true
				if err := add(t.ID); err != nil {
					return nil, err
				}
			}
		}
		if !found {
			return nil, fmt.Errorf("%s with name or ID %q not found", kind, arg)
		}
	}
	if len(s.Args) > 0 {
		return ids, nil
	}
	if err := load(); err != nil {
		return nil, err
	}
	for _, t := range targets {
		if s.All || slices.Contains(s.Names, t.Name) || matchesAnyTag(t.Tags, tags) {
			if err := add(t.ID); err != nil {
				return nil, err
			}
		}
	}
	return ids, nil
}

func validTargetID(id string) bool {
	return strings.TrimSpace(id) != "" && id != "." && id != ".." && !strings.ContainsAny(id, "/%?#\\\r\n")
}

func matchesAnyTag(actual, requested []types.Tag) bool {
	for _, want := range requested {
		for _, tag := range actual {
			if tag.Key == want.Key && tag.Value == want.Value {
				return true
			}
		}
	}
	return false
}
