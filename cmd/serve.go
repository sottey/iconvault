package cmd

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/sottey/iconvault/internal/db"
	"github.com/sottey/iconvault/internal/handlers"
	"github.com/sottey/iconvault/internal/scan"
	"github.com/spf13/cobra"
)

var ServeCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the IconVault web server",
	Run: func(cmd *cobra.Command, args []string) {
		// Flags
		dbPath, _ := cmd.Flags().GetString("db")
		iconsPath, _ := cmd.Flags().GetString("icons")
		port, _ := cmd.Flags().GetInt("port")
		scanFlag, _ := cmd.Flags().GetBool("scan")
		extsFlag, _ := cmd.Flags().GetString("exts")

		// Validate required flags
		if dbPath == "" || iconsPath == "" {
			log.Fatal("Error: --db and --icons flags are required")
		}
		if _, err := os.Stat(iconsPath); os.IsNotExist(err) {
			log.Fatalf("Icons directory does not exist: %s", iconsPath)
		}

		// Build allowed extensions map (for this scan run)
		var allowed map[string]bool
		if extsFlag == "" {
			allowed = nil // use DefaultAllowedExtensions in scanner
		} else {
			allowed = make(map[string]bool)
			for _, ext := range strings.Split(extsFlag, ",") {
				ext = strings.TrimSpace(ext)
				if ext != "" && !strings.HasPrefix(ext, ".") {
					ext = "." + ext
				}
				allowed[strings.ToLower(ext)] = true
			}
		}

		// Connect to DB
		database, err := db.Connect(dbPath)
		if err != nil {
			log.Fatalf("Failed to connect to DB: %v", err)
		}
		defer database.Close()

		if err := db.InitSchema(database); err != nil {
			log.Fatalf("Failed to initialize schema: %v", err)
		}

		// Perform scan if requested
		if scanFlag {
			log.Println("Running initial scan of icons folder...")
			if err := scan.ScanAndSync(database, iconsPath, allowed); err != nil {
				log.Fatalf("Failed to scan icons folder: %v", err)
			}
		}

		// Load HTML templates
		tmpl := template.Must(template.New("").Funcs(template.FuncMap{
			"add": func(a, b int) int { return a + b },
			"sub": func(a, b int) int { return a - b },
			"inSlice": func(val string, list []string) bool {
				for _, v := range list {
					if v == val {
						return true
					}
				}
				return false
			},
		}).ParseGlob("templates/*.html"))

		// Set up router
		r := chi.NewRouter()

		// Serve static files (icons and assets)
		r.Mount("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(iconsPath))))
		r.Mount("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("./static"))))

		// Replace the old "/" route with your NEW paginated handler
		r.Get("/", handlers.ListIconsHandler(database, tmpl))

		// Keep your other routes as before
		r.Get("/search", handlers.HandleSearch(database))
		r.Get("/edit/{id}", handlers.HandleEditGet(database))
		r.Post("/edit/{id}", handlers.HandleEditPost(database))

		// Start server
		addr := fmt.Sprintf(":%d", port)
		log.Printf("IconVault server running at http://localhost%s", addr)
		if err := http.ListenAndServe(addr, r); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	},
}

func init() {
	ServeCmd.Flags().String("db", "", "Path to SQLite database")
	ServeCmd.Flags().String("icons", "", "Root directory of icons")
	ServeCmd.Flags().Int("port", 8080, "Port to serve on")
	ServeCmd.Flags().Bool("scan", false, "Run initial folder scan before serving")
	ServeCmd.Flags().String("exts", "", "Comma-separated list of extensions to scan (e.g. \"jpg,jpeg,png\")")
}
