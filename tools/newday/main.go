// Command newday scaffolds a day folder and downloads its puzzle input.
//
//	go run ./tools/newday -day 1            # scaffold + download input
//	go run ./tools/newday -day 1 -input     # only download input
//
// The input download needs the adventofcode.com `session` cookie in the
// AOC_SESSION env var or in a .env file at the repo root.
package main

import (
	"bufio"
	"bytes"
	"embed"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"text/template"
	"time"
)

const (
	year         = 2026
	registryPath = "cmd/run/days_gen.go"
)

//go:embed templates/*.tmpl
var templates embed.FS

type data struct {
	Day  int
	Pkg  string
	Year int
}

func main() {
	day := flag.Int("day", 0, "day to scaffold (1-25)")
	inputOnly := flag.Bool("input", false, "only download the input")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: newday -day N [-input]")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *day < 1 || *day > 25 {
		fail(errors.New("use -day N with N between 1 and 25"))
	}
	d := data{Day: *day, Pkg: fmt.Sprintf("day%02d", *day), Year: year}
	dir := filepath.Join("days", d.Pkg)

	if !*inputOnly {
		if err := scaffold(dir, d); err != nil {
			fail(err)
		}
		if err := writeRegistry(); err != nil {
			fail(err)
		}
	}
	if err := download(dir, d); err != nil {
		fmt.Fprintln(os.Stderr, "input not downloaded:", err)
		if *inputOnly {
			os.Exit(1)
		}
	}
}

func scaffold(dir string, d data) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	files := map[string]string{
		"day.go.tmpl":      d.Pkg + ".go",
		"part1.go.tmpl":    "part1.go",
		"part2.go.tmpl":    "part2.go",
		"day_test.go.tmpl": d.Pkg + "_test.go",
	}
	for tmplName, out := range files {
		path := filepath.Join(dir, out)
		if _, err := os.Stat(path); err == nil {
			fmt.Println("skip (exists):", path)
			continue
		}
		t, err := template.ParseFS(templates, "templates/"+tmplName)
		if err != nil {
			return err
		}
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		err = t.Execute(f, d)
		f.Close()
		if err != nil {
			return err
		}
		fmt.Println("created:", path)
	}
	return nil
}

var dayDir = regexp.MustCompile(`^day(\d{2})$`)

// writeRegistry regenerates cmd/run/days_gen.go with every days/dayXX package,
// so the runner imports new days without manual edits.
func writeRegistry() error {
	entries, err := os.ReadDir("days")
	if err != nil {
		return err
	}
	var days []data
	for _, e := range entries {
		m := dayDir.FindStringSubmatch(e.Name())
		if !e.IsDir() || m == nil {
			continue
		}
		n, _ := strconv.Atoi(m[1])
		days = append(days, data{Day: n, Pkg: e.Name(), Year: year})
	}
	slices.SortFunc(days, func(a, b data) int { return a.Day - b.Day })

	t, err := template.ParseFS(templates, "templates/registry.go.tmpl")
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, days); err != nil {
		return err
	}
	src, err := format.Source(buf.Bytes())
	if err != nil {
		return fmt.Errorf("formatting %s: %w", registryPath, err)
	}
	if err := os.MkdirAll(filepath.Dir(registryPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(registryPath, src, 0o644); err != nil {
		return err
	}
	fmt.Println("updated:", registryPath)
	return nil
}

func download(dir string, d data) error {
	path := filepath.Join(dir, "input")
	if _, err := os.Stat(path); err == nil {
		fmt.Println("skip (exists):", path)
		return nil
	}
	session := env("AOC_SESSION")
	if session == "" {
		return errors.New("AOC_SESSION not set (env var or .env)")
	}

	url := fmt.Sprintf("https://adventofcode.com/%d/day/%d/input", d.Year, d.Day)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.AddCookie(&http.Cookie{Name: "session", Value: session})
	ua := env("AOC_USER_AGENT")
	if ua == "" {
		ua = "advent-of-code-2026 go input fetcher"
	}
	req.Header.Set("User-Agent", ua)

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, body, 0o644); err != nil {
		return err
	}
	fmt.Println("downloaded:", path)
	return nil
}

// env reads a variable from the environment, falling back to ./.env.
func env(key string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	f, err := os.Open(".env")
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		k, v, ok := strings.Cut(line, "=")
		if ok && strings.TrimSpace(k) == key {
			return strings.Trim(strings.TrimSpace(v), `"'`)
		}
	}
	return ""
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
