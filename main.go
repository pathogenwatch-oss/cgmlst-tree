package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"io"
	"log"
	"os"
	"runtime/pprof"
	"time"
)

var cpuprofile = flag.String("cpuprofile", "", "write cpu profile to file")

func main() {
	flag.Parse()
	if *cpuprofile != "" {
		f, err := os.Create(*cpuprofile)
		if err != nil {
			log.Fatal(err)
		}
		err = pprof.StartCPUProfile(f)
		if err != nil {
			log.Fatal(err)
		}
		defer pprof.StopCPUProfile()
	}
	//file, err := os.Open("testdata/simple_test.json")
	//if err != nil {
	//	panic(err)
	//}

	var stdinReader = bufio.NewReaderSize(os.Stdin, 16000000)
	_main(stdinReader, os.Stdout)
}

func _main(r io.Reader, w io.Writer) ([]CgmlstSt, []int) {
	log.SetFlags(log.Lmicroseconds)
	enc := json.NewEncoder(w)
	progressIn, progressOut := NewProgressWorker()
	defer func() { progressIn <- ProgressEvent{EXIT, 0} }()
	results := make(chan ScoreCacheOutput, 100)

	done := make(chan bool)
	go func() {
		for {
			select {
			case progress := <-progressOut:
				err := enc.Encode(progress)
				if err != nil {
					return
				}
			case result, more := <-results:
				if more {
					err := enc.Encode(result)
					if err != nil {
						return
					}
				} else {
					done <- true
				}
			}
		}
	}()

	request, cache, index, err := parse(r, progressIn)
	if err := index.Complete(); err != nil {
		panic(err)
	}

	var scores ScoresStore
	if scores, err = NewScores(request, &cache, index); err != nil {
		panic(err)
	}

	progressIn <- ProgressEvent{CACHED_SCORES_EXPECTED, scores.Done()}

	tick := time.Tick(time.Second)
	go func() {
		for {
			<-tick
			log.Printf("%d scores remaining\n", scores.Todo())
		}
	}()

	scoreComplete, errChan := scores.RunScoring(*index, progressIn)

	select {
	case err := <-errChan:
		if err != nil {
			panic(err)
		}
	case <-scoreComplete:
	}
	log.Printf("%d scores remaining\n", scores.Todo())

	var distances *[]int
	if distances, err = scores.Distances(); err != nil {
		panic(err)
	}

	matrixFile, matrixErr := os.Create("matrix.txt")
	nameFile, nameErr := os.Create("names.txt")
	if matrixErr != nil {
		panic(matrixFile)
	}
	if nameErr != nil {
		panic(nameErr)
	}
	// Write matrix & scorecache to file
	if err := writeSymmetrical(distances, scores.STs, request.StLinks, matrixFile, nameFile); err != nil {
		panic(err)
	}

	//progressIn <- ProgressEvent{RESULTS_TO_SAVE, int(index.schemeSize) + 1}
	//for c := range scores.formatAsCache(int(index.schemeSize)) {
	//	results <- c
	//	progressIn <- ProgressEvent{SAVED_RESULT, 1}
	//}

	close(results)
	<-done
	return scores.STs, *distances
}
