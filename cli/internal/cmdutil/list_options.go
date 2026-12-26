package cmdutil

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
func AddListOptions(cmd *cobra.Command, fields string) {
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
		q := ReadListOptions(cmd)
		if q.Limit < 0 {
			return fmt.Errorf("--limit must be 0 or greater")
		}
		if q.Page < 0 {
			return fmt.Errorf("--page must be 0 or greater")
		}
		if f.Changed("page") && q.Limit > 0 {
			return fmt.Errorf("--page cannot be used with --limit")
		}
		if f.Changed("page") && q.Size == 0 {
			return fmt.Errorf("--page requires --page-size")
		}
		if f.Changed("page-size") && q.Size <= 0 {
			return fmt.Errorf("--page-size must be positive")
		}
		if f.Changed("sort") && !slices.Contains(strings.Split(fields, ", "), q.Field) {
			return fmt.Errorf("--sort must be one of %s, optionally prefixed with -", fields)
		}
		if f.Lookup("watch") != nil && f.Lookup("watch").Value.String() == "true" && (q.Local() || q.Limit > 0 || q.Size > 0) {
			return fmt.Errorf("--watch cannot be combined with sorting, filtering or pagination")
		}
		return nil
	}
}

type ListOptions struct {
	Limit, Page, Size int
	Filter, Field     string
	Desc              bool
}

func ReadListOptions(cmd *cobra.Command) ListOptions {
	var q ListOptions
	f := cmd.Flags()
	q.Limit, _ = f.GetInt("limit")
	q.Page, _ = f.GetInt("page")
	q.Size, _ = f.GetInt("page-size")
	filter, _ := f.GetString("filter")
	q.Filter = strings.ToLower(filter)
	field, _ := f.GetString("sort")
	q.Field, q.Desc = strings.CutPrefix(field, "-")
	return q
}
func (q ListOptions) Local() bool { return q.Field != "" || q.Filter != "" }

type ListKey struct {
	Name, ID, Slug, Version string
	Sequence                int64
}

func (k ListKey) value(field string) string {
	switch field {
	case "name":
		return k.Name
	case "id":
		return k.ID
	case "slug":
		return k.Slug
	case "version":
		return k.Version
	case "sequence":
		return fmt.Sprintf("%020d", k.Sequence)
	}
	return ""
}
func (k ListKey) matches(filter string) bool {
	for _, v := range []string{k.Name, k.ID, k.Slug, k.Version} {
		if strings.Contains(strings.ToLower(v), filter) {
			return true
		}
	}
	return k.Sequence != 0 && strings.Contains(strconv.FormatInt(k.Sequence, 10), filter)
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

func ListRows[T any](q ListOptions, rows []T, key func(T) ListKey) []T {
	if q.Filter != "" {
		filtered := make([]T, 0, len(rows))
		for _, row := range rows {
			if key(row).matches(q.Filter) {
				filtered = append(filtered, row)
			}
		}
		rows = filtered
	}
	if q.Field != "" {
		rows = slices.Clone(rows)
		slices.SortStableFunc(rows, func(a, b T) int {
			n := compareListValues(q.Field, key(a).value(q.Field), key(b).value(q.Field))
			if q.Desc {
				return -n
			}
			return n
		})
	}
	if q.Limit > 0 {
		return rows[:min(len(rows), q.Limit)]
	}
	if q.Size == 0 {
		return rows
	}
	if q.Page > len(rows)/q.Size {
		return rows[:0]
	}
	rows = rows[q.Page*q.Size:]
	return rows[:min(q.Size, len(rows))]
}
