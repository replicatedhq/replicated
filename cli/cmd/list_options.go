package cmd

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Masterminds/semver"
	"github.com/spf13/cobra"
)

// Each list declares exactly the fields that can participate in a search.
// Avoid matching secrets or other fields that are absent from table output.
func addListOptions(cmd *cobra.Command, fields string) {
	f := cmd.Flags()
	if f.Lookup("limit") == nil {
		f.Int("limit", 0, "Maximum matching rows (0 for all)")
	}
	if f.Lookup("page") == nil {
		f.Int("page", 0, "Zero-based page, requires --page-size")
	}
	if f.Lookup("page-size") == nil {
		f.Int("page-size", 0, "Rows per page. With --limit, return up to the limit across pages.")
	}
	f.String("filter", "", "Case-insensitive substring of "+fields)
	f.String("sort", "", "Sort by "+fields+" (prefix with - for descending)")
	cmd.PreRunE = func(cmd *cobra.Command, _ []string) error {
		q := readListOptions(cmd)
		if q.limit < 0 {
			return fmt.Errorf("--limit must be 0 or greater")
		}
		if q.page < 0 {
			return fmt.Errorf("--page must be 0 or greater")
		}
		if f.Changed("page") && q.limit > 0 {
			return fmt.Errorf("--page cannot be used with --limit")
		}
		if f.Changed("page") && q.size == 0 {
			return fmt.Errorf("--page requires --page-size")
		}
		if f.Changed("page-size") && q.size <= 0 {
			return fmt.Errorf("--page-size must be positive")
		}
		if f.Changed("sort") && !slices.Contains(strings.Split(fields, ", "), q.field) {
			return fmt.Errorf("--sort must be one of %s, optionally prefixed with -", fields)
		}
		if f.Lookup("watch") != nil && f.Lookup("watch").Value.String() == "true" && (q.local() || q.limit > 0 || q.size > 0) {
			return fmt.Errorf("--watch cannot be combined with sorting, filtering or pagination")
		}
		return nil
	}
}

type listOptions struct {
	limit, page, size int
	filter, field     string
	desc              bool
}

func readListOptions(cmd *cobra.Command) listOptions {
	var q listOptions
	f := cmd.Flags()
	q.limit, _ = f.GetInt("limit")
	q.page, _ = f.GetInt("page")
	q.size, _ = f.GetInt("page-size")
	filter, _ := f.GetString("filter")
	q.filter = strings.ToLower(filter)
	field, _ := f.GetString("sort")
	q.field, q.desc = strings.CutPrefix(field, "-")
	return q
}
func (q listOptions) local() bool { return q.field != "" || q.filter != "" }

type listKey struct {
	name, id, slug, version string
	sequence                int64
}

func (k listKey) value(field string) string {
	switch field {
	case "name":
		return k.name
	case "id":
		return k.id
	case "slug":
		return k.slug
	case "version":
		return k.version
	case "sequence":
		return fmt.Sprintf("%020d", k.sequence)
	}
	return ""
}
func (k listKey) matches(filter string) bool {
	for _, v := range []string{k.name, k.id, k.slug, k.version} {
		if strings.Contains(strings.ToLower(v), filter) {
			return true
		}
	}
	return k.sequence != 0 && strings.Contains(strconv.FormatInt(k.sequence, 10), filter)
}

// Keep non-semantic labels in a separate group so the comparison stays
// transitive even when semantic versions and free-form labels are mixed.
func compareListValues(field, a, b string) int {
	if field == "version" {
		left, leftErr := semver.NewVersion(a)
		right, rightErr := semver.NewVersion(b)
		switch {
		case leftErr == nil && rightErr == nil:
			return left.Compare(right)
		case leftErr == nil:
			return -1
		case rightErr == nil:
			return 1
		}
	}
	return strings.Compare(a, b)
}

func listRows[T any](q listOptions, rows []T, key func(T) listKey) []T {
	if q.filter != "" {
		filtered := make([]T, 0, len(rows))
		for _, row := range rows {
			if key(row).matches(q.filter) {
				filtered = append(filtered, row)
			}
		}
		rows = filtered
	}
	if q.field != "" {
		rows = slices.Clone(rows)
		slices.SortStableFunc(rows, func(a, b T) int {
			n := compareListValues(q.field, key(a).value(q.field), key(b).value(q.field))
			if q.desc {
				return -n
			}
			return n
		})
	}
	if q.limit > 0 {
		return rows[:min(len(rows), q.limit)]
	}
	if q.size == 0 {
		return rows
	}
	if q.page > len(rows)/q.size {
		return rows[:0]
	}
	rows = rows[q.page*q.size:]
	return rows[:min(q.size, len(rows))]
}
