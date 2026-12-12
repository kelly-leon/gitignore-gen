package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/kelly-leon/gitignore-gen/internal/detector"
	"github.com/kelly-leon/gitignore-gen/internal/templates"
)

func main() {
	force := flag.Bool("force", false, "Overwrite existing .gitignore")
	updateFlag := flag.Bool("update", false, "Append missing rules to existing .gitignore")
	dryRun := flag.Bool("dry-run", false, "Print output instead of writing to file")
	flag.Parse()

	_, statErr := os.Stat(".gitignore")
	fileExists := statErr == nil
	if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
		fmt.Printf("❌ Failed to check .gitignore: %v\n", statErr)
		os.Exit(1)
	}

	if fileExists && !*force && !*updateFlag && !*dryRun {
		fmt.Println("❌ .gitignore already exists. Use --update to append missing rules, or --force to overwrite.")
		os.Exit(1)
	}

	stacks := detector.DetectStacks()
	if len(stacks) == 0 {
		fmt.Println("⚠️  No specific tech stack detected. Generating generic .gitignore.")
	}

	newContent := templates.BuildGitignore(stacks)

	if *dryRun {
		fmt.Println("--- DRY RUN OUTPUT ---")
		if fileExists && *updateFlag && !*force {
			existingContent, err := os.ReadFile(".gitignore")
			if err != nil {
				fmt.Printf("❌ Failed to read existing .gitignore: %v\n", err)
				os.Exit(1)
			}
			appendContent, _ := missingRules(string(existingContent), newContent)
			fmt.Print(updatedContent(string(existingContent), appendContent))
			return
		}
		fmt.Println(newContent)
		return
	}

	if fileExists && *updateFlag && !*force {
		existingContent, err := os.ReadFile(".gitignore")
		if err != nil {
			fmt.Printf("❌ Failed to read existing .gitignore: %v\n", err)
			os.Exit(1)
		}

		appendContent, rules := missingRules(string(existingContent), newContent)
		if len(rules) == 0 {
			fmt.Println("✅ Existing .gitignore is already up to date.")
			return
		}

		file, err := os.OpenFile(".gitignore", os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			fmt.Printf("❌ Failed to open .gitignore for appending: %v\n", err)
			os.Exit(1)
		}
		_, writeErr := file.WriteString(appendContent)
		closeErr := file.Close()
		if writeErr != nil {
			fmt.Printf("❌ Failed to append to .gitignore: %v\n", writeErr)
			os.Exit(1)
		}
		if closeErr != nil {
			fmt.Printf("❌ Failed to close .gitignore: %v\n", closeErr)
			os.Exit(1)
		}

		fmt.Printf("✅ Appended %d missing rules to existing .gitignore.\n", len(rules))
		return
	}

	err := os.WriteFile(".gitignore", []byte(newContent), 0644)
	if err != nil {
		fmt.Printf("❌ Failed to write .gitignore: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Generated new .gitignore for: %s\n", strings.Join(stacks, ", "))
}

func missingRules(existingContent, newContent string) (string, []string) {
	existingRules := make(map[string]bool)
	for _, line := range strings.Split(existingContent, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			existingRules[line] = true
		}
	}

	var rules []string
	for _, line := range strings.Split(newContent, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || existingRules[line] {
			continue
		}
		existingRules[line] = true
		rules = append(rules, line)
	}

	if len(rules) == 0 {
		return "", nil
	}

	var appendContent strings.Builder
	if existingContent != "" && !strings.HasSuffix(existingContent, "\n") {
		appendContent.WriteByte('\n')
	}
	if existingContent != "" {
		appendContent.WriteByte('\n')
	}
	appendContent.WriteString("# Added by gitignore-gen\n")
	for _, rule := range rules {
		appendContent.WriteString(rule)
		appendContent.WriteByte('\n')
	}

	return appendContent.String(), rules
}

func updatedContent(existingContent, appendContent string) string {
	return existingContent + appendContent
}
