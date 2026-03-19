package semantic

func Compress(tool string, text string, exitCode int) string {
	switch tool {
	case "git":
		return compressGit(text, exitCode)
	case "go":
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
	default:
		return text
	}
}
