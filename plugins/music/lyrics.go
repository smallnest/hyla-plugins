package main

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// LyricLine represents one timed lyric line (with optional bilingual translation).
type LyricLine struct {
	AtMS        int64  `json:"atMs"`
	EndMS       int64  `json:"endMs"`
	Text        string `json:"text"`
	Translation string `json:"translation,omitempty"`
}

var (
	lrcTimeRe = regexp.MustCompile(`\[(\d+):(\d+)(?:[.:](\d+))?\]`)
	lrcMetaRe = regexp.MustCompile(`^\[[a-zA-Z]+:.*\]$`)
)

// ParseLRC parses LRC text into sorted timed lyric lines, merging duplicate
// timestamps into bilingual Text + Translation pairs and ignoring metadata tags.
func ParseLRC(raw string) []LyricLine {
	raw = strings.TrimPrefix(raw, "\ufeff")
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	if strings.TrimSpace(raw) == "" {
		return nil
	}

	var parsed []LyricLine
	for _, line := range strings.Split(raw, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		matches := lrcTimeRe.FindAllStringSubmatchIndex(trimmed, -1)
		if len(matches) == 0 {
			continue
		}
		text := strings.TrimSpace(trimmed[matches[len(matches)-1][1]:])
		if text == "" {
			continue
		}
		for _, m := range matches {
			mins, _ := strconv.Atoi(trimmed[m[2]:m[3]])
			secs, _ := strconv.Atoi(trimmed[m[4]:m[5]])
			var fracMS int64
			if m[6] >= 0 {
				fracStr := trimmed[m[6]:m[7]]
				val, _ := strconv.Atoi(fracStr)
				switch len(fracStr) {
				case 1:
					fracMS = int64(val) * 100
				case 2:
					fracMS = int64(val) * 10
				default:
					for len(fracStr) > 3 {
						val /= 10
						fracStr = fracStr[:len(fracStr)-1]
					}
					fracMS = int64(val)
				}
			}
			atMS := int64(mins)*60_000 + int64(secs)*1_000 + fracMS
			parsed = append(parsed, LyricLine{AtMS: atMS, Text: text})
		}
	}
	if len(parsed) == 0 {
		return nil
	}

	sort.SliceStable(parsed, func(i, j int) bool {
		return parsed[i].AtMS < parsed[j].AtMS
	})

	// Merge adjacent lines sharing the same timestamp into Text + Translation.
	merged := make([]LyricLine, 0, len(parsed))
	for _, l := range parsed {
		if n := len(merged); n > 0 && merged[n-1].AtMS == l.AtMS {
			if merged[n-1].Translation == "" && merged[n-1].Text != l.Text {
				merged[n-1].Translation = l.Text
			}
			continue
		}
		merged = append(merged, l)
	}

	for i := range merged {
		end := merged[i].AtMS + 6000
		if i+1 < len(merged) && merged[i+1].AtMS > merged[i].AtMS {
			end = merged[i+1].AtMS
		}
		merged[i].EndMS = end
	}
	return merged
}

// ActiveLineIndex returns the index of the active lyric line at posMS, or -1 if
// playback is before the first line or lines is empty.
func ActiveLineIndex(lines []LyricLine, posMS int64) int {
	if len(lines) == 0 || posMS < lines[0].AtMS {
		return -1
	}
	idx := sort.Search(len(lines), func(i int) bool {
		return lines[i].AtMS > posMS
	})
	return idx - 1
}

// LoadSidecarLRC reads a sibling .lrc file alongside audioPath, if present.
func LoadSidecarLRC(audioPath string) string {
	if strings.TrimSpace(audioPath) == "" {
		return ""
	}
	ext := filepath.Ext(audioPath)
	stem := strings.TrimSuffix(audioPath, ext)
	for _, cand := range []string{stem + ".lrc", stem + ".LRC"} {
		b, err := os.ReadFile(cand)
		if err == nil && len(b) > 0 {
			return strings.TrimPrefix(string(b), "\ufeff")
		}
	}
	return ""
}

// SidecarLRCPath returns the sibling .lrc path for audioPath, or "" if audioPath is empty.
func SidecarLRCPath(audioPath string) string {
	if strings.TrimSpace(audioPath) == "" {
		return ""
	}
	return strings.TrimSuffix(audioPath, filepath.Ext(audioPath)) + ".lrc"
}

// SaveSidecarLRC atomically writes normalized LRC text to the sibling .lrc file alongside audioPath.
func SaveSidecarLRC(audioPath, lrc string) (string, error) {
	dst := SidecarLRCPath(audioPath)
	if dst == "" {
		return "", errors.New("audio path is required")
	}
	normalized := strings.TrimPrefix(lrc, "\ufeff")
	normalized = strings.ReplaceAll(normalized, "\r\n", "\n")
	if strings.TrimSpace(normalized) == "" {
		return "", errors.New("lyrics content is empty")
	}
	if !strings.HasSuffix(normalized, "\n") {
		normalized += "\n"
	}

	dir := filepath.Dir(dst)
	tmpFile, err := os.CreateTemp(dir, ".lrc-*.tmp")
	if err != nil {
		return "", err
	}
	tmpPath := tmpFile.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmpFile.WriteString(normalized); err != nil {
		_ = tmpFile.Close()
		return "", err
	}
	if err := tmpFile.Chmod(0o644); err != nil {
		_ = tmpFile.Close()
		return "", err
	}
	if err := tmpFile.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmpPath, dst); err != nil {
		return "", err
	}
	cleanup = false
	return dst, nil
}
