package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/liut72/tokcount-cli/internal/token"
)

type fileCount struct {
	Path   string `json:"path"`
	Tokens int    `json:"tokens"`
	Lines  int    `json:"lines"`
	Bytes  int64  `json:"bytes"`
}

type report struct {
	Files       []fileCount `json:"files"`
	TotalTokens int         `json:"total_tokens"`
	TotalFiles  int         `json:"total_files"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("tokcount", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOut := fs.Bool("json", false, "emit JSON report")
	if err := fs.Parse(reorderFlags(args)); err != nil {
		return 2
	}
	paths := fs.Args()
	if len(paths) == 0 {
		paths = []string{"."}
	}

	files, err := collect(paths)
	if err != nil {
		fmt.Fprintln(stderr, "tokcount:", err)
		return 1
	}
	sort.Slice(files, func(i, j int) bool {
		return files[i].Path < files[j].Path
	})

	total := 0
	for _, f := range files {
		total += f.Tokens
	}
	if *jsonOut {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(report{Files: files, TotalTokens: total, TotalFiles: len(files)}); err != nil {
			fmt.Fprintln(stderr, "tokcount:", err)
			return 1
		}
		return 0
	}
	for _, f := range files {
		fmt.Fprintf(stdout, "%8d  %s\n", f.Tokens, f.Path)
	}
	fmt.Fprintf(stdout, "%8d  total (%d files)\n", total, len(files))
	return 0
}

func collect(paths []string) ([]fileCount, error) {
	var out []fileCount
	seen := make(map[string]bool)
	for _, root := range paths {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				if path != root && strings.HasPrefix(d.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if !d.Type().IsRegular() {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			f, err := os.Open(path)
			if err != nil {
				return err
			}
			stats, err := token.Count(f)
			closeErr := f.Close()
			if err != nil {
				return err
			}
			if closeErr != nil {
				return closeErr
			}
			key, err := filepath.Abs(path)
			if err != nil {
				return err
			}
			if seen[key] {
				return nil
			}
			seen[key] = true
			out = append(out, fileCount{
				Path:   path,
				Tokens: stats.Tokens,
				Lines:  stats.Lines,
				Bytes:  info.Size(),
			})
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func reorderFlags(args []string) []string {
	var flags, paths []string
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") && arg != "-" {
			flags = append(flags, arg)
			continue
		}
		paths = append(paths, arg)
	}
	return append(flags, paths...)
}
