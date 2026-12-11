package main

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	releaseHeader = regexp.MustCompile(`(?m)^##\s*\[(\d+\.\d+\.\d+)\]\s*-\s*(\d{4}-\d{2}-\d{2})`)
	semver        = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)$`)
	// info.version only: an indented key inside the top-level `info:` block.
	infoBlock   = regexp.MustCompile(`(?ms)^info:\n(?:[ \t]+.*\n|[ \t]*#.*\n|\n)*`)
	infoVersion = regexp.MustCompile(`(?m)^([ \t]+version:[ \t]*)"?[^"#\n]*"?`)
	jsonVersion = regexp.MustCompile(`(?m)^(  "version":\s*)"[^"]*"`)
)

// latestRelease returns the version and date of the top "## [X.Y.Z] - date" entry.
func latestRelease(changelog string) (version, date string, err error) {
	m := releaseHeader.FindStringSubmatch(changelog)
	if m == nil {
		return "", "", errors.New(`no "## [X.Y.Z] - YYYY-MM-DD" entry in CHANGELOG.md`)
	}
	return m[1], m[2], nil
}

// bump applies patch|minor|major, or accepts an explicit X.Y.Z.
func bump(current, kind string) (string, error) {
	if semver.MatchString(kind) {
		return kind, nil
	}
	m := semver.FindStringSubmatch(current)
	if m == nil {
		return "", fmt.Errorf("current version %q is not X.Y.Z", current)
	}
	major, _ := strconv.Atoi(m[1])
	minor, _ := strconv.Atoi(m[2])
	patch, _ := strconv.Atoi(m[3])
	switch kind {
	case "patch":
		patch++
	case "minor":
		minor, patch = minor+1, 0
	case "major":
		major, minor, patch = major+1, 0, 0
	default:
		return "", fmt.Errorf("invalid bump %q: use patch, minor, major or X.Y.Z", kind)
	}
	return fmt.Sprintf("%d.%d.%d", major, minor, patch), nil
}

// prependEntry adds an empty release entry above the latest one.
func prependEntry(changelog, version, date string) string {
	entry := fmt.Sprintf("## [%s] - %s\n\n- \n\n", version, date)
	if loc := releaseHeader.FindStringIndex(changelog); loc != nil {
		return changelog[:loc[0]] + entry + changelog[loc[0]:]
	}
	return strings.TrimRight(changelog, "\n") + "\n\n" + entry
}

// setConfigVersion rewrites info.version in build/config.yml, nothing else.
func setConfigVersion(cfg, version string) (string, error) {
	loc := infoBlock.FindStringIndex(cfg)
	if loc == nil {
		return "", errors.New("build/config.yml has no info: block")
	}
	block := cfg[loc[0]:loc[1]]
	if !infoVersion.MatchString(block) {
		return "", errors.New("build/config.yml info: block has no version key")
	}
	done := false
	block = infoVersion.ReplaceAllStringFunc(block, func(line string) string {
		if done || strings.HasPrefix(strings.TrimSpace(line), "#") {
			return line
		}
		done = true
		return infoVersion.ReplaceAllString(line, fmt.Sprintf(`${1}"%s"`, version))
	})
	return cfg[:loc[0]] + block + cfg[loc[1]:], nil
}

// setJSONVersion sets the top-level "version" of a 2-space-indented JSON file
// (package.json), keeping key order; adds the key after "{" when missing.
func setJSONVersion(doc, version string) (string, error) {
	if jsonVersion.MatchString(doc) {
		return jsonVersion.ReplaceAllString(doc, fmt.Sprintf(`${1}"%s"`, version)), nil
	}
	i := strings.Index(doc, "{\n")
	if i < 0 {
		return "", errors.New("unexpected JSON layout")
	}
	return doc[:i+2] + fmt.Sprintf("  \"version\": \"%s\",\n", version) + doc[i+2:], nil
}
