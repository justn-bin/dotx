package merge

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
)

var (
	startMarkerRe = regexp.MustCompile(`(?i)^\s*<!--\s*dotx:start\b([^>]*)-->\s*$`)
	endMarkerRe   = regexp.MustCompile(`(?i)^\s*<!--\s*dotx:end\s*-->\s*$`)
)

// MergeMarkdownSection merges a managed Markdown section marked with dotx markers.
// It replaces an existing matching section or appends a new one.
func MergeMarkdownSection(current, incoming []byte, preset, target string) ([]byte, bool, error) {
	if preset == "" || target == "" {
		return nil, false, fmt.Errorf("preset and target are required")
	}

	normalized := normalizeNewlines(current)
	found := findManagedSection(normalized, preset, target)
	startTag := markdownStartMarker(preset, target)
	endTag := "<!-- dotx:end -->"
	newline := detectNewline(string(current))

	rendered := buildMarkdownSection([]byte(incoming), startTag, endTag, newline)
	if found != nil {
		existingInner := normalizeSection(normalized[found.bodyStart:found.bodyEnd])
		firstNewline := strings.Index(rendered, newline)
		lastEnd := strings.LastIndex(rendered, endTag)
		incomingInner := ""
		if firstNewline >= 0 && lastEnd > firstNewline {
			incomingInner = strings.TrimSuffix(rendered[firstNewline+len(newline):lastEnd], newline)
		}

		if existingInner == incomingInner {
			return current, false, nil
		}

		merged := bytes.Buffer{}
		merged.WriteString(normalized[:found.start])
		merged.WriteString(rendered)
		merged.WriteString(normalized[found.end:])
		return []byte(merged.String()), true, nil
	}

	merged := bytes.Buffer{}
	merged.WriteString(normalized)
	if normalized != "" && !strings.HasSuffix(normalized, newline) {
		merged.WriteString(newline)
	}
	if merged.Len() > 0 && !strings.HasSuffix(merged.String(), newline+newline) {
		merged.WriteString(newline)
	}
	merged.WriteString(rendered)

	return []byte(merged.String()), true, nil
}

type markdownSection struct {
	start     int
	end       int
	bodyStart int
	bodyEnd   int
}

func findManagedSection(content, preset, target string) *markdownSection {
	offset := 0
	for offset < len(content) {
		lineEnd := strings.IndexByte(content[offset:], '\n')
		line := ""
		start := offset
		end := len(content)
		if lineEnd >= 0 {
			end = offset + lineEnd + 1
			line = content[offset:end]
		} else {
			line = content[offset:]
		}

		p, t, ok := parseMarker(line)
		if ok && p == preset && t == target {
			bodyStart := end
			searchOffset := end

			for searchOffset < len(content) {
				innerLineEnd := strings.IndexByte(content[searchOffset:], '\n')
				innerEnd := len(content)
				if innerLineEnd >= 0 {
					innerEnd = searchOffset + innerLineEnd + 1
				}
				innerLine := content[searchOffset:innerEnd]

				if endMarkerRe.MatchString(trimLine(innerLine)) {
					return &markdownSection{
						start:     start,
						end:       innerEnd,
						bodyStart: bodyStart,
						bodyEnd:   searchOffset,
					}
				}

				searchOffset = innerEnd
			}
		}

		offset = end
	}
	return nil
}

func parseMarker(line string) (string, string, bool) {
	match := startMarkerRe.FindStringSubmatch(line)
	if len(match) != 2 {
		return "", "", false
	}
	attrs := strings.Fields(match[1])
	var preset string
	var target string
	for _, token := range attrs {
		key, value, ok := strings.Cut(token, "=")
		if !ok {
			continue
		}
		value = strings.Trim(value, `"`)
		switch strings.ToLower(key) {
		case "preset":
			preset = value
		case "target":
			target = value
		}
	}
	if preset == "" || target == "" {
		return "", "", false
	}
	return preset, target, true
}

func buildMarkdownSection(content []byte, startTag, endTag, newline string) string {
	normalized := strings.TrimSuffix(normalizeSection(string(content)), newline)
	var b strings.Builder
	b.WriteString(startTag)
	b.WriteString(newline)
	if normalized != "" {
		b.WriteString(normalized)
		b.WriteString(newline)
	}
	b.WriteString(endTag)
	return b.String()
}

func markdownStartMarker(preset string, target string) string {
	return fmt.Sprintf("<!-- dotx:start preset=%s target=%s -->", preset, target)
}

func normalizeSection(value string) string {
	return strings.TrimSuffix(strings.ReplaceAll(value, "\r\n", "\n"), "\n")
}

func normalizeNewlines(value []byte) string {
	return strings.ReplaceAll(string(value), "\r\n", "\n")
}

func detectNewline(value string) string {
	if strings.Contains(value, "\r\n") {
		return "\r\n"
	}
	return "\n"
}

func trimLine(line string) string {
	return strings.TrimSpace(strings.TrimSuffix(line, "\n"))
}
