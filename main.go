package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/continue/everybodycodes2k25/util"

	_ "github.com/continue/everybodycodes2k25/day01"

	"github.com/joho/godotenv"
)

var testMode bool
var resetMode bool

func init() {
	flag.BoolVar(&testMode, "test", false, "Run in test mode (uses test.txt instead of input.txt)")
	flag.BoolVar(&resetMode, "reset", false, "Delete all input.json files for all days")

	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}
}

func main() {
	flag.Parse()

	if resetMode {
		log.Println("Reset mode: Deleting all input.json files...")
		for _, day := range util.GetSortedDays() {
			filename := fmt.Sprintf("day%02d/input.json", day)
			err := os.Remove(filename)
			if err != nil {
				if os.IsNotExist(err) {
					log.Printf("[Day %02d] input.json not found (already deleted)", day)
				} else {
					log.Printf("[Day %02d] Error deleting input.json: %v", day, err)
				}
			} else {
				log.Printf("[Day %02d] Successfully deleted input.json", day)
			}
		}
		log.Println("Reset complete!")
		return
	}

	if testMode {
		log.Println("Test mode: running...")
	} else {
		log.Println("Input mode: running...")
	}

	for _, day := range util.GetSortedDays() {
		log.Printf("\n=== Day %02d ===\n", day)
		solve := util.GetAllDays()[day]
		solve(testMode)
	}
}
