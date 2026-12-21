package internal

import "os"

const (
	DefaultTagPath     = "./tags"
	DefaultExportPath  = "./export"
	DefaultTagExport   = "tags-export.json"
	DefaultStatsExport = "stats-export.json"
	DefaultMTimeExport = "mtime-export.json"
	StashDBURL         = "https://stashdb.org/graphql"
)

var ExcludePrefixes = []string{"r:", "c:", ".", "stashdb", "Figure", "["}

type Config struct {
	StashAPIKey   string
	StashURL      string
	TagPath       string
	ExportPath    string
	Port          string
	StashDBAPIKey string
}

func LoadConfig() *Config {
	return &Config{
		StashAPIKey:   os.Getenv("STASH_APIKEY"),
		StashURL:      os.Getenv("STASH_URL"),
		TagPath:       getEnv("TAG_PATH", DefaultTagPath),
		ExportPath:    getEnv("EXPORT_PATH", DefaultExportPath),
		Port:          getEnv("PORT", "3000"),
		StashDBAPIKey: os.Getenv("STASHDB_APIKEY"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
