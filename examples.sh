#!/bin/bash

echo "=== GrepCLI Examples ==="
echo ""

echo "Building grepcli..."
go build -o grepcli main.go grep.go
echo ""

echo "1. Basic search for 'error':"
./grepcli error sample.txt
echo ""

echo "2. Case insensitive search for 'error':"
./grepcli -i error sample.txt
echo ""

echo "3. Search with line numbers:"
./grepcli -n error sample.txt
echo ""

echo "4. Count of lines containing 'error':"
./grepcli -c error sample.txt
echo ""

echo "5. Search with 2 lines context:"
./grepcli -C 2 error sample.txt
echo ""

echo "6. Search with 2 lines before context:"
./grepcli -B 2 error sample.txt
echo ""

echo "7. Search with 2 lines after context:"
./grepcli -A 2 error sample.txt
echo ""

echo "8. Inverted search (lines NOT containing 'error'):"
./grepcli -v error sample.txt
echo ""

echo "9. Fixed string search for 'line.':"
./grepcli -F "line." sample.txt
echo ""

echo "10. Regex search for lines ending with '!':"
./grepcli "!$" sample.txt
echo ""

echo "11. Combined flags: case insensitive, line numbers, context:"
./grepcli -i -n -C 1 error sample.txt
echo ""

echo "12. Search for lines containing numbers:"
./grepcli "[0-9]+" sample.txt
echo ""

echo "13. Search for lines with special characters:"
./grepcli "[@#$%^&*()]" sample.txt
echo ""

echo "14. Search for 'error' or 'warning':"
./grepcli "error|warning" sample.txt
echo ""

echo "15. Search for lines starting with 'Some':"
./grepcli "^Some" sample.txt
echo ""

echo "16. Search for lines ending with 'file':"
./grepcli "file$" sample.txt
echo ""

echo "=== Examples Complete ==="
echo ""
echo "You can also test with STDIN:"
echo "echo 'test line with error' | ./grepcli error"
echo ""
echo "Or test with multiple files:"
echo "./grepcli error sample.txt sample.txt"
