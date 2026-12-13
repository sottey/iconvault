package handlers

import (
	"context"
	"database/sql"
	"net/http"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

func HandleSearch(db *sql.DB) http.HandlerFunc {
	return ListIconsHandler(db, homeTmpl)
}

func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}

// Allow a single insertion, deletion, replacement or adjacent transposition.
func oneEdit(a, b string) bool {
	x, y := []rune(a), []rune(b)
	if len(x) > len(y) {
		x, y = y, x
	}
	if len(y)-len(x) > 1 {
		return false
	}
	for i := range x {
		if x[i] == y[i] {
			continue
		}
		if len(x) != len(y) {
			return string(x[i:]) == string(y[i+1:])
		}
		return string(x[i+1:]) == string(y[i+1:]) ||
			(i+1 < len(x) && x[i] == y[i+1] && x[i+1] == y[i] && string(x[i+2:]) == string(y[i+2:]))
	}
	return true
}

const (
	exactRank = iota
	prefixRank
	substringRank
	tokenRank
	fuzzyRank
)

func rank(icon Icon, terms []string, compact string) int {
	stem := strings.TrimSuffix(icon.Filename, "."+icon.Extension)
	name := strings.Join(words(stem), "")
	if name == compact {
		return exactRank
	}
	if strings.HasPrefix(name, compact) {
		return prefixRank
	}
	if strings.Contains(name, compact) {
		return substringRank
	}
	dir := icon.Path[:strings.LastIndex(icon.Path, "/")+1]
	tokens := words(icon.Filename + " " + dir + " " + icon.Tags + " " + icon.Description)
	score := tokenRank
	for _, term := range terms {
		if strings.Contains(name, term) {
			continue
		}
		best := -1
		for _, token := range tokens {
			if strings.Contains(token, term) {
				best = tokenRank
				break
			}
		}
		if best < 0 && utf8.RuneCountInString(term) >= 4 {
			for _, token := range tokens {
				if len(term) <= len(token)+utf8.UTFMax && oneEdit(term, token) {
					best = fuzzyRank
					break
				}
			}
		}
		if best < 0 {
			return -1
		}
		score = max(score, best)
	}
	return score
}

const iconColumns = "SELECT id, path, filename, extension, coalesce(tags,''), coalesce(description,'') FROM icons"

type match struct {
	icon    Icon
	variant variant
	score   int
}

// Collect filter choices before filtering, then rank and group before pagination.
func galleryPage(ctx context.Context, db *sql.DB, data *ListPageData) error {
	rows, err := db.QueryContext(ctx, iconColumns+" ORDER BY id")
	if err != nil {
		return err
	}
	defer rows.Close()
	terms := words(data.Query)
	compact := strings.Join(terms, "")
	collections, resolutions := map[string]bool{}, map[string]bool{}
	var matches []match
	strong := 0
	for rows.Next() {
		var icon Icon
		if err := rows.Scan(&icon.ID, &icon.Path, &icon.Filename, &icon.Extension, &icon.Tags, &icon.Description); err != nil {
			return err
		}
		v := identify(icon)
		collections[v.directory] = true
		if v.resolution != "" {
			resolutions[v.resolution] = true
		}
		if (len(data.Types) > 0 && !slices.Contains(data.Types, icon.Extension)) || !data.accepts(icon, v) {
			continue
		}
		score := 0
		if len(terms) > 0 {
			score = rank(icon, terms, compact)
		}
		if score < 0 {
			continue
		}
		matches = append(matches, match{icon, v, score})
		if score < fuzzyRank {
			strong++
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for dir := range collections {
		data.Collections = append(data.Collections, dir)
	}
	for res := range resolutions {
		data.Resolutions = append(data.Resolutions, res)
	}
	slices.Sort(data.Collections)
	slices.SortFunc(data.Resolutions, compareResolution)
	if len(terms) > 0 {
		sort.SliceStable(matches, func(i, j int) bool { return matches[i].score < matches[j].score })
		if strong >= 5 {
			matches = matches[:strong]
		}
	}
	data.Files = len(matches)
	if data.Grouped {
		tiles := groupMatches(matches)
		data.Total = len(tiles)
		start, end := data.bounds()
		data.Icons = tiles[start:end]
	} else {
		data.Total = data.Files
		start, end := data.bounds()
		for _, m := range matches[start:end] {
			data.Icons = append(data.Icons, tile{Icon: m.icon, Variants: []Icon{m.icon}})
		}
	}
	return nil
}
