package day01

import (
	"log"
	"strings"

	"github.com/continue/everybodycodes2k25/util"
)

const (
	day = 1
)

func init() {
	util.Register(day, Quest)
}

func Quest(isTest bool) {
	/*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=* PART 1 *=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*/
	part := 1
	input := util.ProcessInput(day, part, isTest)

	names := strings.Split(input[0], ",")
	instructions := strings.Split(input[2], ",")

	current := 0
	for _, instr := range instructions {
		switch instr[0] {
		case 'L':
			current -= util.ConvertToInt(instr[1:])
			if current < 0 {
				current = 0
			}
		case 'R':
			current += util.ConvertToInt(instr[1:])
			if current >= len(names) {
				current = len(names) - 1
			}
		}
	}

	log.Printf("[PART %d] The answer is %s\n", part, names[current])

	/*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=* PART 2 *=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*/
	part = 2
	input = util.ProcessInput(day, part, isTest)

	names = strings.Split(input[0], ",")
	instructions = strings.Split(input[2], ",")

	current = 0
	for _, instr := range instructions {
		switch instr[0] {
		case 'L':
			current -= util.ConvertToInt(instr[1:])
		case 'R':
			current += util.ConvertToInt(instr[1:])
		}
	}
	current = util.Mod(current, len(names))

	log.Printf("[PART %d] The answer is %s\n", part, names[current])

	/*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=* PART 3 *=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*=*/
	part = 3
	input = util.ProcessInput(day, part, isTest)

	names = strings.Split(input[0], ",")
	instructions = strings.Split(input[2], ",")

	current = 0
	for _, instr := range instructions {
		index := util.ConvertToInt(instr[1:])
		switch instr[0] {
		case 'L':
			index = util.Mod(-1*index, len(names))
		case 'R':
			index = util.Mod(index, len(names))
		}
		names[0], names[index] = names[index], names[0]
	}

	log.Printf("[PART %d] The answer is %s\n", part, names[0])
}
