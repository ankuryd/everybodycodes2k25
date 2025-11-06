package util

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

const (
	apiUrl = "https://everybody.codes/api"
	cdnUrl = "https://everybody-codes.b-cdn.net/assets"
)

// getSeed retrieves the seed from env or fetches it from the API
func getSeed() (string, error) {
	seed := os.Getenv("SEED")
	if seed != "" {
		return seed, nil
	}

	log.Println("SEED not found in environment, fetching from API...")

	sessionCookie := os.Getenv("SESSION_COOKIE")
	if sessionCookie == "" {
		return "", fmt.Errorf("SESSION_COOKIE environment variable not set")
	}

	req, err := http.NewRequest("GET", fmt.Sprintf("%s/user/me", apiUrl), nil)
	if err != nil {
		return "", fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Cookie", fmt.Sprintf("everybody-codes=%s", sessionCookie))

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("error making request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to fetch user info: status code %d", resp.StatusCode)
	}

	var data map[string]any
	decoder := json.NewDecoder(resp.Body)
	err = decoder.Decode(&data)
	if err != nil {
		return "", fmt.Errorf("error decoding response: %w", err)
	}

	seedVal, ok := data["seed"]
	if !ok {
		return "", fmt.Errorf("seed not found in API response")
	}
	seed = fmt.Sprintf("%v", seedVal)

	err = appendToEnvFile("SEED", seed)
	if err != nil {
		log.Printf("Failed to save SEED to .env file: %v", err)
	} else {
		log.Printf("SEED saved to .env file: %s", seed)
		os.Setenv("SEED", seed)
	}

	return seed, nil
}

// fetchEncryptedInputs retrieves encrypted inputs from the CDN and returns them as a map of part numbers to encrypted text
func fetchEncryptedInputs(event string, day int, seed string) (map[string]string, error) {
	url := fmt.Sprintf("%s/%s/%d/input/%s.json", cdnUrl, event, day, seed)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("error making request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch encrypted inputs: status code %d", resp.StatusCode)
	}

	var inputs map[string]string
	decoder := json.NewDecoder(resp.Body)
	err = decoder.Decode(&inputs)
	if err != nil {
		return nil, fmt.Errorf("error decoding response: %w", err)
	}

	return inputs, nil
}

// fetchAESKeys fetches AES keys from the API and returns them as a map of part numbers to keys
func fetchAESKeys(event string, day int) (map[string]string, error) {
	sessionCookie := os.Getenv("SESSION_COOKIE")
	if sessionCookie == "" {
		return nil, fmt.Errorf("SESSION_COOKIE environment variable not set")
	}

	url := fmt.Sprintf("%s/event/%s/quest/%d", apiUrl, event, day)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Cookie", fmt.Sprintf("everybody-codes=%s", sessionCookie))

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error making request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to fetch AES keys: status code %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	var data map[string]any
	decoder := json.NewDecoder(resp.Body)
	err = decoder.Decode(&data)
	if err != nil {
		return nil, fmt.Errorf("error decoding response: %w", err)
	}

	keys := make(map[string]string)
	for keyName, keyValue := range data {
		if key, ok := keyValue.(string); ok && len(keyName) >= 4 && keyName[:3] == "key" {
			partNum := keyName[3:]
			keys[partNum] = key
		}
	}

	return keys, nil
}
