# GitRevs

A command-line tool that compares two git revisions and creates a zip archive of modified files between them that ready for deployment.

## Usage

```bash
# Build the executable
go build -o build/gitrevs.exe gitrevs.go

# Run with required parameters
gitrevs <rev1> <rev2> [env]
```

## Parameters

- `<rev1>`: First commit hash or tag (required)
- `<rev2>`: Second commit hash or tag (required)
- `[env]`: Environment (optional)
  - `s` or empty: sandbox (default)
  - `l`: live

## Examples

```bash
# Compare two commits with sandbox environment
gitrevs f27bbae4 b768325a s

# Compare two commits with live environment
gitrevs HEAD HEAD~1 l

# Compare two commits (defaults to sandbox environment)
gitrevs v1.0.0 v1.1.0
```

## Features

- **Positional arguments**: Simple command-line interface with ordered parameters
- **Environment handling**: Supports `s` (sandbox) and `l` (live) environments
- **Git validation**: Checks if revisions exist before processing
- **Error handling**: Proper exit codes and descriptive error messages
- **Structured code**: Clean, maintainable Go implementation
- **Cross-platform**: Works on Windows, Linux, and macOS

## Dependencies

- Git (must be available in PATH)
- Zip utility (must be available in PATH)
- Go 1.16+ for building

## Output

The tool creates a zip file named `<rev1>-<rev2>-<env>.zip` containing all files modified between the two specified revisions.

## Architecture

The tool is built with a clean, modular architecture:

- **Main function**: Handles argument parsing and orchestrates the workflow
- **Git operations**: Validates revisions and retrieves modified files
- **Archive creation**: Builds zip archives with proper error handling
- **Environment handling**: Manages sandbox/live environment naming
