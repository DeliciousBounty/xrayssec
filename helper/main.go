package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

func getBranchInfo() (string, string, string, error) {
	branchCmd := exec.Command("git", "branch", "--show-current")
	branchOutput, err := branchCmd.Output()
	if err != nil {
		return "", "", "", fmt.Errorf("failed to get branch name: %v", err)
	}
	branchName := strings.TrimSpace(string(branchOutput))

	commitCmd := exec.Command("git", "log", "-1", "--format=%H")
	commitOutput, err := commitCmd.Output()
	if err != nil {
		return "", "", "", fmt.Errorf("failed to get latest commit: %v", err)
	}
	commitHash := strings.TrimSpace(string(commitOutput))

	subjectCmd := exec.Command("git", "log", "-1", "--format=%s")
	subjectOutput, err := subjectCmd.Output()
	if err != nil {
		return "", "", "", fmt.Errorf("failed to get commit subject: %v", err)
	}
	subject := strings.TrimSpace(string(subjectOutput))

	jiraIDRegex := "[A-Z]+-[0-9]+"
	regex, err := regexp.Compile(jiraIDRegex)
	if err != nil {
		return branchName, commitHash, "", nil
	}

	matches := regex.FindAllString(subject, -1)
	if len(matches) > 0 {
		return branchName, commitHash, matches[0], nil
	}

	return branchName, commitHash, "", nil
}

func validateCommit(commit string) error {
	cmd := exec.Command("git", "rev-parse", "--verify", commit)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("commit '%s' not found. Check fetch depth or commit existence", commit)
	}
	return nil
}

func validateHEAD() error {
	cmd := exec.Command("git", "rev-parse", "--verify", "HEAD")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("HEAD commit not found. Repository may be empty or corrupted")
	}
	return nil
}

func extractJiraIDs(startCommit, jiraIDRegex, currentJiraID string) ([]string, error) {
	cmd := exec.Command("git", "log", "--pretty=format:%s", startCommit+"..HEAD")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get commit messages: %v", err)
	}

	regex, err := regexp.Compile(jiraIDRegex)
	if err != nil {
		return nil, fmt.Errorf("invalid JIRA ID regex: %v", err)
	}

	jiraIDs := make(map[string]bool)

	if currentJiraID != "" && regex.MatchString(currentJiraID) {
		jiraIDs[currentJiraID] = true
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		matches := regex.FindAllString(line, -1)
		for _, match := range matches {
			jiraIDs[match] = true
		}
	}

	var result []string
	for jiraID := range jiraIDs {
		if jiraID != "" {
			result = append(result, jiraID)
		}
	}

	if len(result) == 0 {
		fmt.Fprintf(os.Stderr, "⚠️  No JIRA IDs found in commit range %s..HEAD\n", startCommit)
	}

	return result, nil
}

func checkGitRepository() error {
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("not in a git repository")
	}
	return nil
}

func writeToFile(filename string, data []byte) error {
	dir := filepath.Dir(filename)
	if dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory: %v", err)
		}
	}

	return os.WriteFile(filename, data, 0644)
}

func displayUsage() {
	fmt.Println("JIRA Evidence Tool - XraySec Pentest Edition")
	fmt.Println("")
	fmt.Println("Usage:")
	fmt.Println("  ./main [OPTIONS] <start_commit>")
	fmt.Println("  ./main <jira_id1> [jira_id2] [jira_id3] ...")
	fmt.Println("")
	fmt.Println("Options:")
	fmt.Println("  -r, --regex PATTERN   JIRA ID regex pattern (default: '[A-Z]+-[0-9]+')")
	fmt.Println("  -o, --output FILE     Output file (default: transformed_jira_data.json)")
	fmt.Println("  --extract-only        Only extract JIRA IDs, don't fetch details")
	fmt.Println("  --extract-from-git    Legacy mode")
	fmt.Println("  -h, --help            Display this help message")
	fmt.Println("")
	fmt.Println("Environment Variables:")
	fmt.Println("  JIRA_API_TOKEN  JIRA API token")
	fmt.Println("  JIRA_URL        JIRA instance URL")
	fmt.Println("  JIRA_USERNAME   JIRA username")
	fmt.Println("  JIRA_ID_REGEX   JIRA ID regex pattern")
}

func main() {
	var (
		jiraIDRegex    = flag.String("r", "", "JIRA ID regex pattern")
		outputFile     = flag.String("o", "", "Output file for JIRA data")
		extractOnly    = flag.Bool("extract-only", false, "Only extract JIRA IDs")
		extractFromGit = flag.Bool("extract-from-git", false, "Legacy mode")
		help           = flag.Bool("h", false, "Display help message")
		helpLong       = flag.Bool("help", false, "Display help message")
	)
	flag.Parse()

	if *help || *helpLong {
		displayUsage()
		return
	}

	if *extractFromGit {
		args := flag.Args()
		if len(args) < 2 {
			fmt.Println("Usage: ./main --extract-from-git <start_commit> <regex>")
			os.Exit(1)
		}

		startCommit := args[0]
		regex := args[1]

		branchName, commitHash, currentJiraID, err := getBranchInfo()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting branch info: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("BRANCH_NAME: %s\n", branchName)
		fmt.Printf("JIRA ID: %s\n", currentJiraID)
		fmt.Printf("START_COMMIT: %s\n", commitHash)

		if err := validateHEAD(); err != nil {
			fmt.Fprintf(os.Stderr, "❌ %v\n", err)
			os.Exit(0)
		}
		if err := validateCommit(startCommit); err != nil {
			fmt.Fprintf(os.Stderr, "❌ %v\n", err)
			os.Exit(0)
		}

		jiraIDs, err := extractJiraIDs(startCommit, regex, currentJiraID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error extracting JIRA IDs: %v\n", err)
			os.Exit(1)
		}

		if len(jiraIDs) == 0 {
			fmt.Println("No JIRA IDs found")
			os.Exit(0)
		}

		fmt.Println(strings.Join(jiraIDs, ","))
		return
	}

	args := flag.Args()

	if len(args) == 0 {
		fmt.Println("Error: start_commit is required")
		displayUsage()
		os.Exit(1)
	}

	startCommit := args[0]

	if !*extractOnly && len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		pattern := "[A-Z]+-[0-9]+"
		if *jiraIDRegex != "" {
			pattern = *jiraIDRegex
		}
		regex, err := regexp.Compile(pattern)
		if err == nil && regex.MatchString(args[0]) {
			processJiraIDs(args)
			return
		}
	}

	if *jiraIDRegex == "" {
		*jiraIDRegex = os.Getenv("JIRA_ID_REGEX")
		if *jiraIDRegex == "" {
			*jiraIDRegex = "[A-Z]+-[0-9]+"
		}
	}

	if *outputFile == "" {
		*outputFile = os.Getenv("OUTPUT_FILE")
		if *outputFile == "" {
			*outputFile = "transformed_jira_data.json"
		}
	}

	if err := checkGitRepository(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("=== JIRA Details Fetching Process ===")
	fmt.Printf("Start Commit: %s\n", startCommit)
	fmt.Printf("JIRA ID Regex: %s\n", *jiraIDRegex)
	fmt.Printf("Output File: %s\n", *outputFile)
	fmt.Println("")

	fmt.Println("Step 1: Extracting JIRA IDs from git commits...")

	branchName, commitHash, currentJiraID, err := getBranchInfo()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting branch info: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Branch: %s\n", branchName)
	fmt.Printf("Latest Commit: %s\n", commitHash)

	if err := validateHEAD(); err != nil {
		fmt.Fprintf(os.Stderr, "❌ %v\n", err)
		os.Exit(0)
	}

	if err := validateCommit(startCommit); err != nil {
		fmt.Fprintf(os.Stderr, "❌ %v\n", err)
		os.Exit(0)
	}

	jiraIDs, err := extractJiraIDs(startCommit, *jiraIDRegex, currentJiraID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error extracting JIRA IDs: %v\n", err)
		os.Exit(1)
	}

	if len(jiraIDs) == 0 {
		fmt.Println("No JIRA IDs found in commit range")
		os.Exit(0)
	}

	fmt.Printf("Found JIRA IDs: %s\n", strings.Join(jiraIDs, ", "))

	if *extractOnly {
		fmt.Println(strings.Join(jiraIDs, ","))
		return
	}

	fmt.Println("")
	fmt.Println("Step 2: Fetching JIRA details...")

	jiraClient, err := NewJiraClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating JIRA client: %v\n", err)
		os.Exit(1)
	}

	response := jiraClient.FetchJiraDetails(jiraIDs)

	fmt.Println("")
	fmt.Println("Step 3: Writing results...")

	jsonBytes, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error marshaling JSON: %v\n", err)
		os.Exit(1)
	}

	if err := writeToFile(*outputFile, jsonBytes); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing to file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("JIRA data saved to: %s\n", *outputFile)

	attachMarkdown := os.Getenv("ATTACH_OPTIONAL_CUSTOM_MARKDOWN_TO_EVIDENCE")
	if attachMarkdown == "true" {
		if err := GenerateMarkdownReport(response, *outputFile); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Failed to generate markdown report: %v\n", err)
		}
	} else {
		fmt.Println("Step 4: Skipping markdown report generation")
	}

	fmt.Println("")
	fmt.Println("=== Process completed successfully ===")
}

func processJiraIDs(jiraIDs []string) {
	jiraClient, err := NewJiraClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating JIRA client: %v\n", err)
		os.Exit(1)
	}

	response := jiraClient.FetchJiraDetails(jiraIDs)

	jsonBytes, err := json.Marshal(response)
	if err != nil {
		fmt.Println("Error marshaling JSON", err)
		os.Exit(1)
	}

	os.Stdout.Write(jsonBytes)
}
