package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

func parseEnv(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	env := make(map[string]string)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.IndexByte(line, '=')
		if idx < 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		// Strip surrounding quotes
		if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		}
		env[key] = val
	}
	return env, scanner.Err()
}

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: envdiff <file1.env> <file2.env>")
		fmt.Println()
		fmt.Println("Compare two .env files and show differences.")
		os.Exit(1)
	}

	env1, err := parseEnv(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	env2, err := parseEnv(os.Args[2])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	allKeys := make(map[string]bool)
	for k := range env1 { allKeys[k] = true }
	for k := range env2 { allKeys[k] = true }

	var keys []string
	for k := range allKeys { keys = append(keys, k) }
	sort.Strings(keys)

	diffs := 0
	for _, k := range keys {
		v1, in1 := env1[k]
		v2, in2 := env2[k]

		if in1 && !in2 {
			fmt.Printf("- %-30s = %s  (only in %s)\n", k, v1, os.Args[1])
			diffs++
		} else if !in1 && in2 {
			fmt.Printf("+ %-30s = %s  (only in %s)\n", k, v2, os.Args[2])
			diffs++
		} else if v1 != v2 {
			fmt.Printf("~ %-30s : %q → %q\n", k, v1, v2)
			diffs++
		}
	}

	if diffs == 0 {
		fmt.Println("Files are identical.")
	} else {
		fmt.Printf("\n%d difference(s) found.\n", diffs)
	}
}
