package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {

	if len(os.Args) < 3 {
		log.Fatal("You need two arguments")
	}

	args1 := os.Args[1]

	dirPath := os.Args[2]

	allFiles := make([]MigrationFile, 0)

	if args1 != "scan" {
		log.Fatal("Unknown command :", args1)
	}

	files, err := os.ReadDir(dirPath)

	if err != nil {
		log.Fatal("An error occured while trying to read path: ", err)
	}

	for _, file := range files {

		if !strings.HasSuffix(file.Name(), ".sql") {
			continue
		}

		if file.IsDir() {
			continue
		}

		itemInfo, err := file.Info()
		if err != nil {
			log.Fatal("There was an error", err)
		}

		hash := computeFileHash(filepath.Join(dirPath, itemInfo.Name()))

		filesToAppend := MigrationFile{
			Name: itemInfo.Name(),
			Path: filepath.Join(dirPath, itemInfo.Name()),
			Size: itemInfo.Size(),
			Hash: hash,
		}
		allFiles = append(allFiles, filesToAppend)
	}

	if len(allFiles) < 1 {
		log.Fatal("No .sql files found in", dirPath)
	}

	sort.Slice(allFiles, func(i, j int) bool {
		return allFiles[i].Name < allFiles[j].Name
	})

	fmt.Println("Name | Path | Size")
	fmt.Println("----------------------------")
	for _, item := range allFiles {
		fmt.Printf("%s | %s | %d bytes  | %s \n", item.Name, item.Path, item.Size, item.Hash)
	}
}

func computeFileHash(fileName string) string {
	fileHandler, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}

	defer fileHandler.Close()

	hasher := sha256.New()

	if _, err := io.Copy(hasher, fileHandler); err != nil {
		log.Fatal(err)
	}

	hash := hex.EncodeToString(hasher.Sum(nil))

	return hash
}

type MigrationFile struct {
	Name string
	Path string
	Size int64
	Hash string
}
