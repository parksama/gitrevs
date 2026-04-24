package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func main() {
	// Get command line arguments
	args := os.Args[1:] // Skip program name

	// Check if required arguments are provided
	if len(args) < 2 {
		fmt.Println("Usage: gitrevs <rev1> <rev2> [env]")
		fmt.Println("  <rev1>: The first commit hash or tag.")
		fmt.Println("  <rev2>: The second commit hash or tag.")
		fmt.Println("  <env>: Environment (s for sandbox, l for live, optional)")
		os.Exit(1)
	}

	rev1 := args[0]
	rev2 := args[1]
	env := ""
	if len(args) >= 3 {
		env = args[2]
	}

	// Handle environment parameter
	switch env {
	case "", "s":
		env = "sandbox"
	case "l":
		env = "live"
	default:
		fmt.Printf("Invalid parameter: %s\n", env)
		os.Exit(1)
	}

	// Validate git revisions
	if !isValidRevision(rev1) {
		fmt.Printf("Error: Invalid commit hash or tag: %s\n", rev1)
		os.Exit(1)
	}

	if !isValidRevision(rev2) {
		fmt.Printf("Error: Invalid commit hash or tag: %s\n", rev2)
		os.Exit(1)
	}

	// Get modified files between revisions
	modifiedFiles, err := getModifiedFiles(rev1, rev2)
	if err != nil {
		fmt.Printf("Error getting modified files: %v\n", err)
		os.Exit(1)
	}

	if len(modifiedFiles) == 0 {
		fmt.Printf("No modified files found between %s and %s.\n", rev1, rev2)
		os.Exit(0)
	}

	// print modified files
	fmt.Printf("Modified files:\n")
	for _, file := range modifiedFiles {
		fmt.Printf(" - %s\n", file)
	}
	fmt.Println("--------------------------------------------------")

	// Create archive name
	baseName := fmt.Sprintf("%s-%s-%s", rev1, rev2, env)
	archiveName := baseName + ".zip"

	// Create zip archive
	if err := createZipArchive(archiveName, modifiedFiles); err != nil {
		fmt.Printf("Error: Failed to create archive: %s\n", archiveName)
		fmt.Printf("Error details: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Created archive: %s\n", archiveName)

	// extract archive to directory named baseName
	fmt.Printf("Extracting archive: %s to directory: %s\n", archiveName, baseName)
	cmd := exec.Command("unzip", archiveName, "-d", baseName)
	if err := cmd.Run(); err != nil {
		fmt.Printf("Error: Failed to extract archive: %s\n", archiveName)
		fmt.Printf("Error details: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Extracted archive to directory: %s\n", baseName)

	// open directory
	fmt.Printf("Opening directory: %s\n", baseName)
	OpenExplorer(baseName)
}

// isValidRevision checks if a git revision is valid
func isValidRevision(rev string) bool {
	cmd := exec.Command("git", "rev-parse", "--quiet", "--verify", rev)
	err := cmd.Run()
	return err == nil
}

// getModifiedFiles returns a list of files modified between two revisions
func getModifiedFiles(rev1, rev2 string) ([]string, error) {
	cmd := exec.Command("git", "diff", "--name-only", rev1, rev2)
	output, err := cmd.Output()

	if err != nil {
		return nil, err
	}

	if len(output) == 0 {
		return []string{}, nil
	}

	// Split by newlines and filter out empty lines
	files := strings.Split(strings.TrimSpace(string(output)), "\n")
	var result []string
	for _, file := range files {
		if strings.TrimSpace(file) != "" {
			result = append(result, file)
		}
	}

	return result, nil
}

// createZipArchive creates a zip file containing the specified files
func createZipArchive(archiveName string, files []string) error {
	if len(files) == 0 {
		return fmt.Errorf("no files to archive")
	}

	// Build zip command
	args := []string{archiveName}
	args = append(args, files...)

	cmd := exec.Command("zip", args...)
	return cmd.Run()
}

func OpenExplorer(path string) error {
	var cmd string
	var args []string

	switch runtime.GOOS {
	case "windows":
		cmd = "explorer"
		args = []string{path}
	case "darwin":
		cmd = "open"
		args = []string{path}
	default: // Linux and other unix-like
		cmd = "xdg-open"
		args = []string{path}
	}

	return exec.Command(cmd, args...).Start()
}
