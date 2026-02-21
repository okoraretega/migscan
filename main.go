package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {

	if len(os.Args) < 3 {
		log.Fatal("You need two arguments")
	}

	args1 := os.Args[1]

	dirPath := os.Args[2]

	allFiles := make([]string, 0)

	if args1 != "scan" {
		log.Fatal("Unknown command :", args1)
	}

	files, err := os.ReadDir(dirPath)

	if err != nil {
		log.Fatal("An error occured while trying to read path: ", err)
	}

	for _, file := range files {

		if strings.HasSuffix(file.Name(), ".sql") {
			allFiles = append(allFiles, file.Name())
		}
	}

	if len(allFiles) < 1 {
		log.Fatal("No .sql files found in", dirPath)
	}

	for _, item := range allFiles {
		fmt.Println(item)
	}

	remember()
}

func remember() {
	files, err := os.ReadDir("./migrations")
	if err == nil {
		fmt.Println(files)
	} else {
		fmt.Println(err)
	}
}
