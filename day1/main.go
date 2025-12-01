package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

type Instruction struct {
	Direction rune
	Distance  int
}

type Dial struct {
	Min     int
	Max     int
	Current int
	Start   int
}

func (d *Dial) Turn(i Instruction) {

	if i.Direction == 'L' {
		d.Current = ((d.Current-i.Distance)%(d.Max+1) + (d.Max + 1)) % (d.Max + 1)
	}

	if i.Direction == 'R' {
		d.Current = (d.Current + i.Distance) % (d.Max + 1)
	}

}

func (d *Dial) AtZero() bool {
	return d.Current == 0
}

func main() {

	dial := Dial{Min: 0, Max: 99, Current: 50, Start: 50}
	var instructions = make([]Instruction, 4768)

	file, err := os.Open("input.txt")

	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		direction := []rune(line[:1])[0]
		distance, err := strconv.Atoi(line[1:])

		if err != nil {
			fmt.Println(err)
			log.Fatal("Error converting distance to a number")
		}
		instructions = append(instructions, Instruction{Direction: direction, Distance: distance})
	}

	password := 0

	for _, instruction := range instructions {

		dial.Turn(instruction)
		if dial.AtZero() {
			password++
		}
	}

	fmt.Printf("PASSWORD IS: %d\n", password)

}
