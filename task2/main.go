package main

import (
	"fmt"
	"strconv"
	"strings"
)

func NewRoom(rows, cols int) [][]bool {
	room := make([][]bool, rows)
	for i := 0; i < rows; i++ {
		room[i] = make([]bool, cols)
	}
	return room
}

func Reserve(room [][]bool, seat string) error {
	if len(seat) < 2 {
		return fmt.Errorf("invalid seat %q", seat)
	}

	rowChar := seat[0]
	if rowChar < 'A' || rowChar > 'Z' {
		return fmt.Errorf("invalid seat %q", seat)
	}

	colNum, err := strconv.Atoi(seat[1:])
	if err != nil || colNum < 1 {
		return fmt.Errorf("invalid seat %q", seat)
	}

	r := int(rowChar - 'A')
	c := colNum - 1

	if r < 0 || r >= len(room) || c < 0 || c >= len(room[0]) {
		return fmt.Errorf("seat %s does not exist", seat)
	}

	if room[r][c] {
		return fmt.Errorf("seat %s is already taken", seat)
	}

	room[r][c] = true
	return nil
}

func FindBlock(room [][]bool, k int) (string, bool) {
	for r := 0; r < len(room); r++ {
		freeCount := 0
		for c := 0; c < len(room[r]); c++ {
			if !room[r][c] {
				freeCount++
				if freeCount == k {
					startCol := c - k + 1
					seatName := fmt.Sprintf("%c%d", 'A'+r, startCol+1)
					return seatName, true
				}
			} else {
				freeCount = 0
			}
		}
	}
	return "", false
}

func ReserveBlock(room [][]bool, k int) ([]string, error) {
	startSeat, ok := FindBlock(room, k)
	if !ok {
		return nil, fmt.Errorf("no block of %d free seats", k)
	}

	r := int(startSeat[0] - 'A')
	startCol, _ := strconv.Atoi(startSeat[1:])
	c := startCol - 1

	seats := make([]string, 0, k)
	for i := 0; i < k; i++ {
		room[r][c+i] = true
		seatName := fmt.Sprintf("%c%d", 'A'+r, c+i+1)
		seats = append(seats, seatName)
	}
	return seats, nil
}

func Render(room [][]bool) string {
	var b strings.Builder

	// Top header with seat numbers
	b.WriteString(" ")
	for c := 1; c <= len(room[0]); c++ {
		b.WriteString(fmt.Sprintf(" %d", c))
	}
	b.WriteString("\n")

	// Each row with letter and seats
	for r := 0; r < len(room); r++ {
		b.WriteString(fmt.Sprintf("%c", 'A'+r))
		for c := 0; c < len(room[r]); c++ {
			if room[r][c] {
				b.WriteString(" X")
			} else {
				b.WriteString(" .")
			}
		}
		if r < len(room)-1 {
			b.WriteString("\n")
		}
	}

	return b.String()
}

func Occupancy(room [][]bool) float64 {
	taken := 0
	total := len(room) * len(room[0])
	for r := 0; r < len(room); r++ {
		for c := 0; c < len(room[r]); c++ {
			if room[r][c] {
				taken++
			}
		}
	}
	return float64(taken) / float64(total) * 100
}

func main() {
	room := NewRoom(4, 8)

	initialSeats := []string{"A3", "A4", "B1", "B2", "B3", "B7", "C5", "D2"}
	for _, s := range initialSeats {
		_ = Reserve(room, s)
	}

	invalidSeats := []string{"Z1", "A9", "A3", "B"}
	for _, s := range invalidSeats {
		if err := Reserve(room, s); err != nil {
			fmt.Println("error:", err)
		}
	}

	blocks := []int{3, 6, 7}
	for _, k := range blocks {
		seats, err := ReserveBlock(room, k)
		if err != nil {
			fmt.Println("block error:", err)
		} else {
			fmt.Printf("block of %d: %v\n", k, seats)
		}
	}

	fmt.Println(Render(room))
	fmt.Printf("occupancy: %.1f%%\n", Occupancy(room))
}
