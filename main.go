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

	num := 7

	switch {
	case 1 == num:
		fmt.Println("Hey")

	default:
		fmt.Println("Nooo")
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

		if strings.HasSuffix(file.Name(), "sql") {
			allFiles = append(allFiles, file.Name())
		}
	}

	if len(allFiles) < 1 {
		log.Fatal("No .sql files found in", dirPath)
	}

	for _, item := range allFiles {
		fmt.Println(item)
	}
}
