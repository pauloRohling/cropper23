package main

import (
	"log"
	"os"
)

func validateDir(path string) {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		log.Fatalf("'%s' directory does not exist", path)
	}
	if !info.IsDir() {
		log.Fatalf("'%s' path is not a directory", path)
	}
}
