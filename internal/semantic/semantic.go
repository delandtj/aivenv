package semantic

// Compress applies tool-specific output compression based on the tool hint and exit code.
func Compress(tool string, text string, exitCode int) string {
	switch tool {
	case "git":
		return compressGit(text, exitCode)
	case "go", "test", "build":
		return compressGo(text, exitCode)
	case "pytest", "python":
		return compressPython(text, exitCode)
	case "cargo", "rustc":
		return compressRust(text, exitCode)
	case "npm", "yarn", "bun", "pnpm":
		return compressNode(text, exitCode)
	case "make":
		return compressMake(text, exitCode)
	case "docker":
		return compressDocker(text, exitCode)
	case "help":
		return compressHelp(text, exitCode)
	case "json":
		return compressJSON(text, exitCode)
	default:
		return text
	}
}
