package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <gguf-file> [lines]\n", filepath.Base(os.Args[0]))
		fmt.Fprintf(os.Stderr, "\n  lines  Number of lines to display (default: 10)\n")
		os.Exit(1)
	}

	filename := os.Args[1]
	lines := 10
	if len(os.Args) >= 3 {
		if _, err := fmt.Sscanf(os.Args[2], "%d", &lines); err != nil || lines < 1 {
			fmt.Fprintf(os.Stderr, "Error: invalid line count '%s'\n", os.Args[2])
			os.Exit(1)
		}
	}

	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	reader := bufio.NewReader(file)

	fmt.Printf("File: %s\n", filename)
	fmt.Printf("Lines: %d\n\n", lines)
	fmt.Printf("%-10s | %-50s | %s\n", "Offset", "HEX", "ASCII")
	fmt.Println("----------+----------------------------------------------------+----------")

	offset := 0
	for i := 0; i < lines; i++ {
		data := make([]byte, 16)
		n, err := reader.Read(data)
		if n == 0 {
			if err != nil {
				break
			}
			continue
		}

		hexStr := hex.EncodeToString(data[:n])
		var formattedHex string
		for j := 0; j < len(hexStr); j += 2 {
			if j > 0 {
				formattedHex += " "
			}
			formattedHex += hexStr[j : j+2]
		}

		asciiStr := ""
		for _, b := range data[:n] {
			if b >= 32 && b < 127 {
				asciiStr += string(b)
			} else {
				asciiStr += "."
			}
		}

		fmt.Printf("0x%08X | %-50s | %s\n", offset, formattedHex, asciiStr)
		offset += n

		if err != nil {
			break
		}
	}
}
