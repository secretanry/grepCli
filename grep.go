package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"sync"
)

// GrepOptions holds all the configuration options for the grep processor
type GrepOptions struct {
	Pattern       string
	AfterContext  int
	BeforeContext int
	CountOnly     bool
	IgnoreCase    bool
	Invert        bool
	FixedString   bool
	LineNumbers   bool
}

// GrepProcessor handles the core grep functionality
type GrepProcessor struct {
	options *GrepOptions
	regex   *regexp.Regexp
	pattern string
}

// NewGrepProcessor creates a new grep processor with the given options
func NewGrepProcessor(options *GrepOptions) *GrepProcessor {
	pattern := options.Pattern

	if options.IgnoreCase {
		pattern = "(?i)" + pattern
	}

	if options.FixedString {
		pattern = regexp.QuoteMeta(pattern)
	}

	regex, err := regexp.Compile(pattern)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid regex pattern: %v\n", err)
		os.Exit(1)
	}

	return &GrepProcessor{
		options: options,
		regex:   regex,
		pattern: pattern,
	}
}

// ProcessFiles processes multiple files concurrently
func (g *GrepProcessor) ProcessFiles(files []string) error {
	var wg sync.WaitGroup
	errChan := make(chan error, len(files))

	for _, filename := range files {
		wg.Add(1)
		go func(fname string) {
			defer wg.Done()
			if err := g.processFile(fname); err != nil {
				errChan <- fmt.Errorf("error processing %s: %w", fname, err)
			}
		}(filename)
	}

	wg.Wait()
	close(errChan)

	for err := range errChan {
		if err != nil {
			return err
		}
	}

	return nil
}

// ProcessReader processes input from a reader (STDIN)
func (g *GrepProcessor) ProcessReader(reader io.Reader, source string) error {
	return g.processReader(reader, source)
}

// processFile processes a single file
func (g *GrepProcessor) processFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("failed to open file %s: %w", filename, err)
	}
	defer file.Close()

	return g.processReader(file, filename)
}

// processReader processes input from any reader
func (g *GrepProcessor) processReader(reader io.Reader, source string) error {
	scanner := bufio.NewScanner(reader)
	var lines []string
	var lineNum int

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
		lineNum++
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading from %s: %w", source, err)
	}

	return g.processLinesWithContext(lines, source)
}

// processLinesWithContext processes lines with before/after context
func (g *GrepProcessor) processLinesWithContext(lines []string, source string) error {
	var matches []int
	var matchCount int

	for i, line := range lines {
		matched := g.regex.MatchString(line)
		if g.options.Invert {
			matched = !matched
		}

		if matched {
			matches = append(matches, i)
			matchCount++
		}
	}

	if g.options.CountOnly {
		if len(lines) > 0 {
			fmt.Printf("%d\n", matchCount)
		}
		return nil
	}

	for _, matchIndex := range matches {
		if err := g.printMatchWithContext(lines, matchIndex, source); err != nil {
			return err
		}
	}

	return nil
}

// printMatchWithContext prints a match with its surrounding context
func (g *GrepProcessor) printMatchWithContext(lines []string, matchIndex int, source string) error {
	start := max(0, matchIndex-g.options.BeforeContext)
	end := min(len(lines), matchIndex+g.options.AfterContext+1)

	hasContext := start < matchIndex || end > matchIndex+1

	for i := start; i < end; i++ {
		line := lines[i]
		isMatch := i == matchIndex

		var prefix string
		if g.options.LineNumbers {
			prefix = fmt.Sprintf("%d:", i+1)
		}

		var separator string
		if isMatch {
			if hasContext {
				separator = ":"
			} else {
				separator = ""
			}
		} else if i < matchIndex {
			separator = "-"
		} else {
			separator = "-"
		}

		if prefix != "" {
			fmt.Printf("%s%s%s\n", prefix, separator, line)
		} else {
			fmt.Printf("%s\n", line)
		}
	}

	if hasContext {
		fmt.Println("--")
	}

	return nil
}
