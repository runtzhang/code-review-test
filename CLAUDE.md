# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go test repository (`code-review-test`) designed for testing code review capabilities. The codebase intentionally contains buggy code with various runtime panic scenarios.

## Repository Structure

- `main.go` - Single entry point containing intentionally buggy functions demonstrating common Go runtime errors:
  - `buggyFunction()` - Nil map assignment (main.go:7-10)
  - `anotherBuggyFunction()` - Slice index out of bounds (main.go:14-17)
  - `nilPointerDereference()` - Nil pointer dereference (main.go:21-24)

## Development Commands

### Building and Running

```bash
# Build the program
go build -o code-review-test main.go

# Run directly
go run main.go
```

Note: The program will panic when run due to intentional bugs. Uncomment different function calls in `main()` to test different panic scenarios.

### Testing

This repository does not currently have test files. To add tests:

```bash
# Run all tests (when created)
go test ./...

# Run tests with verbose output
go test -v ./...

# Run a specific test
go test -run TestFunctionName
```

## Code Context

This repository appears to be a minimal test case for demonstrating Go panic scenarios and code review functionality. When working with this code:

- The bugs are intentional - they demonstrate nil map assignment, slice bounds errors, and nil pointer dereferences
- The main function calls these buggy functions to trigger panics
- This is likely used for testing automated code review tools or teaching common Go pitfalls
