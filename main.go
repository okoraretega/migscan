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

type MigrationFile struct {
	Name      string
	Path      string
	Size      int64
	Hash      string
	Operation string
}

// Note: This would only check for the first operation in a file
func dectetOperation(sql string) string {
	s := strings.ToUpper(sql)

	switch {
	case strings.Contains(s, "CREATE TABLE"):
		return "CREATE_TABLE"
	case strings.Contains(s, "ALTER TABLE"):
		return "ALTER_TABLE"
	case strings.Contains(s, "DROP TABLE"):
		return "DROP_TABLE"
	default:
		return "UNKNOWN"
	}
}

func main() {

	if len(os.Args) < 3 {
		log.Fatal("You need two arguments")
	}

	args1 := os.Args[1]

	dirPath := os.Args[2]

	var allFiles []MigrationFile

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

		content, err := os.ReadFile(filepath.Join(dirPath, itemInfo.Name()))
		if err != nil {
			log.Fatal(err)
		}

		operation := dectetOperation(string(content))

		hash := computeFileHash(filepath.Join(dirPath, itemInfo.Name()))

		filesToAppend := MigrationFile{
			Name:      itemInfo.Name(),
			Path:      filepath.Join(dirPath, itemInfo.Name()),
			Size:      itemInfo.Size(),
			Hash:      hash,
			Operation: operation,
		}
		allFiles = append(allFiles, filesToAppend)
	}

	if len(allFiles) < 1 {
		log.Fatal("No .sql files found in", dirPath)
	}

	sort.Slice(allFiles, func(i, j int) bool {
		return allFiles[i].Name < allFiles[j].Name
	})

	fmt.Println("Name | Path | Size | Operation")
	fmt.Println("----------------------------")
	for _, item := range allFiles {
		fmt.Printf("%s | %s | %d bytes  | %s | %s \n", item.Name, item.Path, item.Size, item.Hash, item.Operation)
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
