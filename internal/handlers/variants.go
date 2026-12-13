package handlers

import (
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type galleryFilters struct {
	Appearance, Resolution, Collection, Metadata string
	Grouped                                      bool
}

func (f galleryFilters) params() url.Values {
	params := url.Values{}
	for key, value := range map[string]string{
		"appearance": f.Appearance, "resolution": f.Resolution, "collection": f.Collection, "metadata": f.Metadata,
	} {
		if value != "" {
			params.Set(key, value)
		}
	}
	if f.Grouped {
		params.Set("group", "1")
	}
	return params
}

type variant struct {
	base, directory, appearance, resolution string
}

var variantSuffix = regexp.MustCompile(`(?i)(?:[-_](dark|light)|[-_@]([1-9][0-9]*)x)$`)

func identify(icon Icon) variant {
	v := variant{base: strings.TrimSuffix(icon.Filename, path.Ext(icon.Filename)), directory: path.Dir(icon.Path), appearance: "default"}
	for {
		m := variantSuffix.FindStringSubmatch(v.base)
		if m == nil || len(m[0]) == len(v.base) {
			break
		}
		if m[1] != "" && v.appearance == "default" {
			v.appearance = strings.ToLower(m[1])
		} else if m[2] != "" && v.resolution == "" {
			v.resolution = m[2] + "x"
		} else {
			break
		}
		v.base = strings.TrimSuffix(v.base, m[0])
	}
	return v
}

func (f galleryFilters) accepts(icon Icon, v variant) bool {
	tagged := strings.Trim(icon.Tags, " ,\t\n\r") != ""
	return (f.Appearance == "" || f.Appearance == v.appearance) &&
		(f.Resolution == "" || f.Resolution == v.resolution) &&
		(f.Collection == "" || f.Collection == v.directory) &&
		(f.Metadata != "tagged" || tagged) && (f.Metadata != "untagged" || !tagged)
}

type tile struct {
	Icon
	Base     string
	Variants []Icon
}

// Matches arrive in rank order. Keep that order between families and use
// the plain file, or the highest scale available, for equally ranked previews.
func groupMatches(matches []match) []tile {
	type family struct{ directory, base string }
	index := make(map[family]int)
	var groups [][]match
	for _, m := range matches {
		key := family{m.variant.directory, m.variant.base}
		i, ok := index[key]
		if !ok {
			i = len(groups)
			index[key] = i
			groups = append(groups, nil)
		}
		groups[i] = append(groups[i], m)
	}
	tiles := make([]tile, len(groups))
	for i, group := range groups {
		slices.SortStableFunc(group, func(a, b match) int {
			if a.score != b.score {
				return a.score - b.score
			}
			av, bv := a.variant, b.variant
			if av.appearance != bv.appearance {
				if av.appearance == "default" {
					return -1
				}
				if bv.appearance == "default" {
					return 1
				}
				return strings.Compare(av.appearance, bv.appearance)
			}
			if av.resolution == "" || bv.resolution == "" {
				return strings.Compare(av.resolution, bv.resolution)
			}
			return compareResolution(bv.resolution, av.resolution)
		})
		t := tile{Icon: group[0].icon, Base: group[0].variant.base}
		for _, m := range group {
			t.Variants = append(t.Variants, m.icon)
		}
		tiles[i] = t
	}
	return tiles
}

func compareResolution(a, b string) int {
	x, _ := strconv.Atoi(strings.TrimSuffix(a, "x"))
	y, _ := strconv.Atoi(strings.TrimSuffix(b, "x"))
	return x - y
}
