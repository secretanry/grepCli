package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	afterContext := flag.Int("A", 0, "Print N lines after each match")
	beforeContext := flag.Int("B", 0, "Print N lines before each match")
	context := flag.Int("C", 0, "Print N lines of context around each match")
	countOnly := flag.Bool("c", false, "Print only count of matching lines")
	ignoreCase := flag.Bool("i", false, "Ignore case")
	invert := flag.Bool("v", false, "Invert match")
	fixedString := flag.Bool("F", false, "Treat pattern as fixed string")
	lineNumbers := flag.Bool("n", false, "Print line numbers")

	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Fprintf(os.Stderr, "Usage: %s [flags] pattern [file...]\n", os.Args[0])
		flag.PrintDefaults()
		os.Exit(1)
	}

	pattern := flag.Arg(0)
	files := flag.Args()[1:]

	if *context > 0 {
		*afterContext = *context
		*beforeContext = *context
	}

	processor := NewGrepProcessor(&GrepOptions{
		Pattern:       pattern,
		AfterContext:  *afterContext,
		BeforeContext: *beforeContext,
		CountOnly:     *countOnly,
		IgnoreCase:    *ignoreCase,
		Invert:        *invert,
		FixedString:   *fixedString,
		LineNumbers:   *lineNumbers,
	})

	var err error
	if len(files) == 0 {
		err = processor.ProcessReader(os.Stdin, "<stdin>")
	} else {
		err = processor.ProcessFiles(files)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
