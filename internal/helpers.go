package internal

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/fatih/color"
	"github.com/indium114/slag"
)

const dbFilename = ".pricetagdb.json"
const iconFilename = ".pricetagicons.json"

type TagColor string

const (
	Red    TagColor = "red"
	Orange TagColor = "orange"
	Yellow TagColor = "yellow"
	Green  TagColor = "green"
	Blue   TagColor = "blue"
	Cyan   TagColor = "cyan"
	Purple TagColor = "purple"
	White  TagColor = "white"
	Black  TagColor = "black"
)

// Check if a tag color is valid or not
func (c TagColor) IsValid() bool {
	switch c {
	case Red, Orange, Yellow, Green, Blue, Cyan, Purple, White, Black:
		return true
	default:
		return false
	}
}

type FiletypeIcon struct {
	Icon  string   `json:"icon"`
	Color TagColor `json:"color"`
}

type PricetagDB struct {
	Tags  map[string]TagColor     `json:"tags"`
	Icons map[string]FiletypeIcon `json:"icons"`
	Paths map[string][]string     `json:"paths"`
}

type PricetagDBFile struct {
	Tags  map[string]TagColor `json:"tags"`
	Paths map[string][]string `json:"paths"`
}

type IconDBFile struct {
	Icons map[string]FiletypeIcon `json:"icons"`
}

var ValidColors = []string{
	"red", "orange", "yellow",
	"green", "blue", "cyan", "purple",
	"black", "white",
}

// Get the canonical path for a given filepath
func CanonicalPath(p string) (string, error) {
	if p == "" {
		return "", nil
	}

	// Expand ~
	if strings.HasPrefix(p, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		p = filepath.Join(home, strings.TrimPrefix(p, "~"))
	}

	// Make absolute
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}

	// Resolve symlinks (optional but recommended)
	resolved, err := filepath.EvalSymlinks(abs)
	if err == nil {
		abs = resolved
	}

	// Clean path (remove ./, ../, etc.)
	return filepath.Clean(abs), nil
}

// Initialise a new database
func NewDB() *PricetagDB {
	return &PricetagDB{
		Tags:  make(map[string]TagColor),
		Icons: make(map[string]FiletypeIcon),
		Paths: make(map[string][]string),
	}
}

// Check whether or not the database being used is ./.pricetagdb.json or ~/.pricetagdb.json
func ResolveDBPath() (string, string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", "", err
	}

	// Check current directory
	cwd, err := os.Getwd()
	if err != nil {
		return "", "", err
	}

	localPath := filepath.Join(cwd, dbFilename)

	if _, err := os.Stat(localPath); err == nil {
		// Local DB exists, use it
		return localPath, filepath.Join(home, iconFilename), nil
	}

	// Check for a pricetag db in the parent directories
	path := cwd
	for path != "/" {
		dbPath := filepath.Join(path, dbFilename)
		if _, err := os.Stat(dbPath); err == nil {
			return dbPath, filepath.Join(home, iconFilename), nil
		}
		path = filepath.Dir(path)
	}

	// Fallback to home directory
	return filepath.Join(home, dbFilename), filepath.Join(home, iconFilename), nil
}

// Load the database
func LoadDB() (*PricetagDB, string, error) {
	dbFilePath, iconFilePath, err := ResolveDBPath()
	if err != nil {
		return nil, "", err
	}

	// If DB doesn't exist at resolved path, return empty DB
	if _, err := os.Stat(dbFilePath); os.IsNotExist(err) {
		return NewDB(), dbFilePath, nil
	}

	dbFileData, err := os.ReadFile(dbFilePath)
	if err != nil {
		return nil, "", err
	}
	iconFileData, err := os.ReadFile(iconFilePath)
	if err != nil {
		return nil, "", err
	}

	var db PricetagDB
	var dbFile PricetagDBFile
	var iconFile IconDBFile
	if err := json.Unmarshal(dbFileData, &dbFile); err != nil {
		return nil, "", err
	}
	if err := json.Unmarshal(iconFileData, &iconFile); err != nil {
		return nil, "", err
	}

	db.Tags = dbFile.Tags
	db.Paths = dbFile.Paths
	db.Icons = iconFile.Icons

	if db.Tags == nil {
		db.Tags = make(map[string]TagColor)
	}
	if db.Icons == nil {
		db.Icons = make(map[string]FiletypeIcon)
	}
	if db.Paths == nil {
		db.Paths = make(map[string][]string)
	}

	return &db, dbFilePath, nil
}

// Save the database
func SaveDB(db *PricetagDB, path string) error {
	var pricetagDB PricetagDBFile
	var iconDB IconDBFile
	pricetagDB.Tags = db.Tags
	pricetagDB.Paths = db.Paths
	iconDB.Icons = db.Icons

	pricetagData, err := json.MarshalIndent(pricetagDB, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, pricetagData, 0644); err != nil {
		return err
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	iconData, err := json.MarshalIndent(iconDB, "", "  ")
	if err != nil {
		return err
	}

	iconFilePath := filepath.Join(home, iconFilename)

	// check if ~/.pricetagicons.json is writable
	// if not; skip writing since it is probably managed with home-manager or something similar
	f, err := os.OpenFile(iconFilePath, os.O_WRONLY, 0)
	if err != nil {
		slag.Hint("skipping writing %s since it is read-only and likely managed by an external program like home-manager", iconFilePath)
		return nil
	}
	f.Close()

	if err := os.WriteFile(iconFilePath, iconData, 0644); err != nil {
		return err
	}

	return nil
}

// Print a string in color
func Colorize(text string, c TagColor) string {
	switch c {
	case Red:
		return color.New(color.FgRed).Sprint(text)
	case Orange:
		return color.New(color.FgHiYellow).Sprint(text)
	case Yellow:
		return color.New(color.FgYellow).Sprint(text)
	case Green:
		return color.New(color.FgGreen).Sprint(text)
	case Blue:
		return color.New(color.FgBlue).Sprint(text)
	case Cyan:
		return color.New(color.FgCyan).Sprint(text)
	case Purple:
		return color.New(color.FgMagenta).Sprint(text)
	case Black:
		return color.New(color.FgBlack).Sprint(text)
	case White:
		return color.New(color.FgWhite).Sprint(text)
	default:
		return text
	}
}
