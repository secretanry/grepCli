# GrepCLI

## Features

- **Pattern Matching**: Support for both regular expressions and fixed string matching
- **Context Display**: Show lines before (-B), after (-A), or around (-C) matches
- **Case Insensitive**: Ignore case with the -i flag
- **Inverted Matching**: Show lines that don't match with -v
- **Line Numbering**: Display line numbers with -n
- **Count Only**: Show only the count of matching lines with -c
- **Fixed String**: Treat pattern as literal text with -F
- **Concurrent Processing**: Multiple files processed concurrently for better performance
- **Production Ready**: Comprehensive error handling, race condition prevention, and clean code

## Supported Flags

| Flag | Description | Example |
|------|-------------|---------|
| `-A N` | Print N lines after each match | `-A 2` |
| `-B N` | Print N lines before each match | `-B 3` |
| `-C N` | Print N lines of context around each match | `-C 2` |
| `-c` | Print only count of matching lines | `-c` |
| `-i` | Ignore case | `-i` |
| `-v` | Invert match (show non-matching lines) | `-v` |
| `-F` | Treat pattern as fixed string | `-F` |
| `-n` | Print line numbers | `-n` |

## Installation

### Prerequisites
- Go 1.24 or later

### Build from Source
```bash
git clone https://github.com/secretanry/grepCli.git
cd grepCli
make build
```

### Install to your system
```bash
make install
```

## Usage Examples

### Basic Pattern Matching
```bash
# Search for "error" in a file
./grepcli error logfile.txt

# Search for "error" in multiple files
./grepcli error *.log

# Search for "error" from STDIN
echo "some error message" | ./grepcli error
```

### Case Insensitive Search
```bash
# Find "ERROR", "error", "Error", etc.
./grepcli -i error logfile.txt
```

### Context Display
```bash
# Show 2 lines before and after each match
./grepcli -C 2 "error" logfile.txt

# Show 3 lines before each match
./grepcli -B 3 "error" logfile.txt

# Show 1 line after each match
./grepcli -A 1 "error" logfile.txt
```

### Line Numbering
```bash
# Show line numbers with matches
./grepcli -n "error" logfile.txt
```

### Count Only
```bash
# Count how many lines contain "error"
./grepcli -c "error" logfile.txt
```

### Inverted Matching
```bash
# Show lines that don't contain "error"
./grepcli -v "error" logfile.txt
```

### Fixed String Matching
```bash
# Treat "error.*" as literal text, not regex
./grepcli -F "error.*" logfile.txt
```

### Combined Flags
```bash
# Case insensitive, line numbers, 2 lines context
./grepcli -i -n -C 2 "error" logfile.txt

# Count only, case insensitive
./grepcli -c -i "ERROR" logfile.txt
```

### Regular Expression Examples
```bash
# Match lines starting with "error"
./grepcli "^error" logfile.txt

# Match lines ending with "error"
./grepcli "error$" logfile.txt

# Match lines containing "error" or "warning"
./grepcli "error|warning" logfile.txt

# Match lines with "error" followed by any number
./grepcli "error[0-9]+" logfile.txt
```

## Testing

Run the comprehensive test suite:

```bash
make test
```

Run tests with race condition detection:

```bash
make race
```

Run tests with coverage:

```bash
make coverage
```

## Code Quality

- **GoFmt**: All code is properly formatted
- **GoLint**: Passes all linting checks
- **Race Condition Free**: No data races in concurrent operations

## Edge Cases Handled

- **Empty Files**: Gracefully handles files with no content
- **No Matches**: Properly handles cases where no lines match
- **Context Boundaries**: Correctly handles context at file boundaries
- **Invalid Regex**: Provides clear error messages for invalid patterns
- **File Permissions**: Handles permission errors gracefully
- **Large Files**: Efficiently processes files of any size

## Comparison with Unix Grep

This implementation closely follows the behavior of the standard Unix grep command:

- **Flag Compatibility**: All standard flags work as expected
- **Output Format**: Matches Unix grep output format
- **Context Handling**: Proper context display with separators
- **Error Handling**: Similar error reporting and exit codes
- **Performance**: Competitive performance with native grep

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Ensure all tests pass
6. Submit a pull request

## License

This project is open source and available under the MIT License.

## Performance Benchmarks

The utility is designed for high performance:

- **Concurrent Processing**: Multiple files processed simultaneously
- **Memory Efficient**: Minimal memory footprint for large files
- **Fast Regex**: Optimized regular expression matching
- **I/O Optimized**: Efficient file reading and processing
