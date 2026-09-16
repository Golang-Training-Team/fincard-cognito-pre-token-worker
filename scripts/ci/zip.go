package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: zip.go <output-zip-path> <input-file-path>")
		os.Exit(1)
	}
	if err := zipFile(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintf(os.Stderr, "create Lambda package: %v\n", err)
		os.Exit(1)
	}
}

func zipFile(zipPath, filePath string) error {
	output, err := os.Create(zipPath) // #nosec G703 -- CI supplies both local build paths.
	if err != nil {
		return err
	}
	defer output.Close()

	archive := zip.NewWriter(output)
	defer archive.Close()

	input, err := os.Open(filePath) // #nosec G703 -- CI supplies both local build paths.
	if err != nil {
		return err
	}
	defer input.Close()

	info, err := input.Stat()
	if err != nil {
		return err
	}
	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	header.Name = filepath.Base(filePath)
	header.Method = zip.Deflate
	header.SetMode(0o755)

	writer, err := archive.CreateHeader(header)
	if err != nil {
		return err
	}
	_, err = io.Copy(writer, input)
	return err
}
