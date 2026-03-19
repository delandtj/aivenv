package semantic

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	dockerStep  = regexp.MustCompile(`(?m)^Step \d+/\d+ :`)
	dockerLayer = regexp.MustCompile(`(?m)^( ---> |Removing intermediate)`)
	dockerPull  = regexp.MustCompile(`(?m)^[a-f0-9]+: (Pull complete|Already exists|Pulling|Waiting|Downloading|Extracting)`)
)

func compressDocker(text string, exitCode int) string {
	if exitCode != 0 {
		return text
	}
	if dockerStep.MatchString(text) {
		return compressDockerBuild(text)
	}
	if dockerPull.MatchString(text) {
		return compressDockerPull(text)
	}
	return text
}

func compressDockerBuild(text string) string {
	lines := strings.Split(text, "\n")
	var result []string
	for _, line := range lines {
		if dockerStep.MatchString(line) {
			result = append(result, strings.TrimSpace(line))
		}
		if dockerLayer.MatchString(line) {
			continue
		}
	}
	return strings.Join(result, "\n") + "\n"
}

func compressDockerPull(text string) string {
	lines := strings.Split(text, "\n")
	pullCount := 0
	existCount := 0
	var other []string
	for _, line := range lines {
		if strings.Contains(line, "Pull complete") {
			pullCount++
		} else if strings.Contains(line, "Already exists") {
			existCount++
		} else if strings.TrimSpace(line) != "" && !dockerPull.MatchString(line) {
			other = append(other, strings.TrimSpace(line))
		}
	}
	var result []string
	if pullCount > 0 {
		result = append(result, fmt.Sprintf("pulled %d layers", pullCount))
	}
	if existCount > 0 {
		result = append(result, fmt.Sprintf("%d cached", existCount))
	}
	result = append(result, other...)
	return strings.Join(result, "\n") + "\n"
}
