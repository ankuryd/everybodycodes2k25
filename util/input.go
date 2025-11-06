package util

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func ProcessInput(day int, part int, isTest bool) []string {
	filename := fmt.Sprintf("day%02d/input.json", day)
	if isTest {
		filename = fmt.Sprintf("day%02d/test.json", day)
	}

	validateInput(day, isTest, filename)

	file, err := os.Open(filename)
	if err != nil {
		log.Fatalf("Error opening file '%s': %v", filename, err)
	}
	defer file.Close()

	var inputs map[string]string
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&inputs)
	if err != nil {
		log.Fatalf("Error decoding JSON from '%s': %v", filename, err)
	}

	input, ok := inputs[strconv.Itoa(part)]
	if !ok {
		log.Fatalf("Part %d not found in input file '%s'", part, filename)
	}

	lines := strings.Split(strings.TrimSpace(input), "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}

	return lines
}

func validateInput(day int, isTest bool, filename string) {
	_, err := os.Stat(filename)
	if os.IsNotExist(err) {
		if isTest {
			log.Fatalf("Test input file '%s' not found", filename)
		} else {
			log.Printf("Downloading input for day %d\n", day)
			err := DownloadInput(day)
			if err != nil {
				log.Fatalf("Error downloading input for day %d: %v", day, err)
			}
		}
	}
}

// DownloadInput fetches and decrypts the input for the given day
func DownloadInput(day int) error {
	seed, err := getSeed()
	if err != nil {
		return fmt.Errorf("failed to get seed: %w", err)
	}

	event := os.Getenv("EVENT")
	if event == "" {
		return fmt.Errorf("EVENT environment variable not set")
	}

	encryptedInputs, err := fetchEncryptedInputs(event, day, seed)
	if err != nil {
		return fmt.Errorf("failed to fetch encrypted inputs: %w", err)
	}

	keys, err := fetchAESKeys(event, day)
	if err != nil {
		return fmt.Errorf("failed to fetch AES keys: %w", err)
	}

	decryptedInputs := make(map[string]string)
	for part, encryptedText := range encryptedInputs {
		key, ok := keys[part]
		if !ok {
			log.Printf("No AES key found for part %s, skipping", part)
			continue
		}

		decrypted, err := decrypt(key, encryptedText)
		if err != nil {
			return fmt.Errorf("failed to decrypt part %s: %w", part, err)
		}
		decryptedInputs[part] = decrypted
	}

	filename := fmt.Sprintf("day%02d/input.json", day)
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file '%s': %w", filename, err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "    ")
	err = encoder.Encode(decryptedInputs)
	if err != nil {
		return fmt.Errorf("failed to write JSON to file: %w", err)
	}

	log.Printf("Successfully downloaded and decrypted input for day %d", day)
	return nil
}
