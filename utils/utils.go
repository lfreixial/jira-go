package utils

import (
	"bytes"
	"log"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

func LogInfo(message string) {
	log.Printf("[INFO] %s\n", message)
}

func LogError(message string) {
	log.Fatalf("[ERROR] %s\n", message)
}

func CapitalizeWords(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		words[i] = strings.Title(w)
	}
	return strings.Join(words, " ")
}

func FormatTitle(s string) string {
	return strings.ReplaceAll(s, "_", " ")
}

func StripExtension(filename string) string {
	return strings.TrimSuffix(filename, filepath.Ext(filename))
}

func RunCommand(command string) (string, error) {
	cmd := exec.Command("bash", "-c", command)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return out.String(), err
}

func ExtractJiraEpicKey(output string) string {
	lines := strings.Split(output, "\n")

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		log.Printf("Line %d: '%s'", i, trimmed) // Debug print lines

		if strings.Contains(trimmed, "/browse/") {
			re := regexp.MustCompile(`[A-Z0-9]+-\d+`)
			match := re.FindString(trimmed)
			if match != "" {
				return match
			}
		}
	}
	return ""
}
