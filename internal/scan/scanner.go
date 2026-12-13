package scan

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DefaultAllowedExtensions defines the global default file types we index
var DefaultAllowedExtensions = map[string]bool{
	".png":  true,
	".svg":  true,
	".webp": true,
	".ico":  true,
	".jpg":  true,
	".jpeg": true,
}

// ScanAndSync walks the root directory and ensures all found icons are in the DB.
//
// The allowed parameter is a map of allowed extensions for *this* scan.
// If nil, it falls back to DefaultAllowedExtensions.
func ScanAndSync(db *sql.DB, root string, allowed map[string]bool) error {
	if allowed == nil {
		allowed = DefaultAllowedExtensions
	}

	count := 0
	total := 0

	fmt.Println("Starting scan...")

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if strings.HasPrefix(info.Name(), ".") {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if !allowed[ext] {
			return nil
		}

		total++

		// Relative path from root
		relPath, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}

		filename := filepath.Base(path)
		extension := strings.TrimPrefix(ext, ".")
		fmt.Printf("  + Evaluating: %s\n", relPath)

		// Check if exists in DB
		var exists int
		query := `SELECT COUNT(1) FROM icons WHERE path = ?`
		err = db.QueryRow(query, relPath).Scan(&exists)
		if err != nil {
			return fmt.Errorf("DB query error: %w", err)
		}

		if exists == 0 {
			// Insert new row
			insert := `
				INSERT INTO icons (path, filename, extension, tags, description)
				VALUES (?, ?, ?, '', '')
			`
			_, err := db.Exec(insert, relPath, filename, extension)
			if err != nil {
				return fmt.Errorf("DB insert error: %w", err)
			}

			count++
			fmt.Printf("  + Added: %s\n", relPath)
		}

		return nil
	})

	if err != nil {
		return err
	}

	fmt.Printf("Scan complete.\n  Total files scanned: %d\n  New icons added: %d\n", total, count)
	return nil
}
