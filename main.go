package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

func main() {
	if len(os.Args) < 3 {
		log.Fatal("Usage: cropper23 <input_dir> <output_dir>")
	}

	inputDir := os.Args[1]
	outputDir := os.Args[2]

	validateDir(inputDir)
	validateDir(outputDir)

	numWorkers := runtime.NumCPU()
	log.Printf("Starting with %d workers", numWorkers)

	jobs := make(chan ResizeTask, numWorkers*2)
	var wg sync.WaitGroup

	for i := 1; i <= numWorkers; i++ {
		wg.Go(func() { worker(i, jobs) })
	}

	err := filepath.Walk(inputDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		switch filepath.Ext(info.Name()) {
		case ".jpg", ".jpeg", ".png", ".webp":
		default:
			return nil
		}

		outputPath := filepath.Join(outputDir, info.Name())
		jobs <- ResizeTask{inputPath: path, outputPath: outputPath}
		return nil
	})

	if err != nil {
		log.Fatal(err)
	}

	close(jobs)
	wg.Wait()
	log.Println("Done.")
}

func worker(id int, tasks <-chan ResizeTask) {
	for task := range tasks {
		log.Printf("[Worker %d] Processing: %s", id, task.inputPath)

		if err := task.Process(); err != nil {
			log.Printf("[Worker %d] Error on '%s': %s", id, task.inputPath, err)
			continue
		}

		log.Printf("[Worker %d] Saved: %s", id, task.outputPath)
	}
}
