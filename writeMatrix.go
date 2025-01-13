package main

import (
	"fmt"
	"golang.org/x/exp/maps"
	"io"
	"log"
)

func writeSymmetrical(distances *[]int, sts []CgmlstSt, StToId map[string][]string, matrixWriter io.Writer, nameWriter io.Writer) error {

	log.Printf("Writing matrix\n")

	numSts := len(sts)

	if len(*distances) != numSts*(numSts-1)/2 {
		return fmt.Errorf("not enough distances to write a symmetrical matrix for size %d", numSts)
	}

	// Expected format for output:
	//     n
	//         0 0.000000 1.000000 2.000000
	//         1 1.000000 0.000000 3.000000
	//         2 2.000000 3.000000 0.000000
	//
	// Where 'n' is the number of distances.

	numGenomes := 0
	for _, genomes := range maps.Values(StToId) {
		numGenomes += len(genomes)
	}

	_, err := fmt.Fprintf(matrixWriter, "    %d\n", numGenomes)

	currentPosition := 0
	currentName := 0
	// Do the first row as it's unusual
	increment := 0
	for currentStIndex := 0; currentStIndex < len(StToId); currentStIndex++ {
		for _, genome := range StToId[sts[currentStIndex]] {
			row := fmt.Sprintf("%10d", currentName) // Print the row number (name)
			_, err = fmt.Fprintf(nameWriter, "%s,%d\n", genome, currentName)
			currentPosition = increment
			for j := 0; j < currentStIndex; j++ { // Go through the previous genomes
				for range StToId[sts[j]] {
					row += fmt.Sprintf(" %.6f", float64((*distances)[currentPosition]))
				}
				currentPosition++
			}
			for range StToId[sts[currentStIndex]] {
				row += fmt.Sprintf(" %.6f", 0.0)
			}
			scoreIndex := currentPosition
			for j := currentStIndex + 1; j < len(StToId); j++ { // Go through the remaining genomes
				scoreIndex += j - 1
				for range StToId[sts[j]] {
					row += fmt.Sprintf(" %.6f", float64((*distances)[scoreIndex]))
				}
			}
			_, err = fmt.Fprintf(matrixWriter, "%s\n", row)
			if err != nil {
				return err
			}
			currentName += 1
		}
		increment += currentStIndex
	}
	if err != nil {
		return err
	}
	return nil
}
