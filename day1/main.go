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
	Max           int
	Current       int
	Start         int
	FullRotations int
}

func (d *Dial) Turn(i Instruction) {
	var next = 0
	if i.Direction == 'L' {
		next = d.Current - i.Distance
	}

	if i.Direction == 'R' {
		next = d.Current + i.Distance
	}

	if next < 0 && next != 0 {
		d.FullRotations++
		next = next + 100

	}
	d.FullRotations += next % d.Max
	d.Current = ((next)%(d.Max) + (d.Max)) % (d.Max)

}

func (d *Dial) AtZero() bool {
	return d.Current == 0
}

func main() {

	dial := Dial{Max: 100, Current: 50, Start: 50}
	var instructions = make([]Instruction, 0)
	file, err := os.Open("sample.txt")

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

	fmt.Printf("PASSWORD IS: %d\n", password+dial.FullRotations)

}
