package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	mode := flag.String("mode", "", "Operation mode: zip, unzip, encrypt, decrypt")
	input := flag.String("in", "", "Input file/folder path")
	output := flag.String("out", "", "Output file/folder path")
	password := flag.String("pass", "", "Password for encryption/decryption (required for encrypt/decrypt)")
	force := flag.Bool("force", false, "Overwrite existing output (files or directories)")

	flag.Parse()

	if *mode == "" || *input == "" || *output == "" {
		fmt.Println("Usage: securezip -mode <zip|unzip|encrypt|decrypt> -in <input> -out <output> [-pass <password>] [-force]")
		os.Exit(1)
	}

	switch *mode {
	case "zip":
		ensureNotOverwrite(*output, *force)
		if err := Zip(*input, *output); err != nil {
			log.Fatal("Zip failed:", err)
		}
		fmt.Println("Successfully zipped:", *output)

	case "unzip":
		ensureNotOverwrite(*output, *force)
		if err := UnZip(*input, *output); err != nil {
			log.Fatal("Unzip failed:", err)
		}
		fmt.Println("Successfully unzipped to:", *output)

	case "encrypt":
		if *password == "" {
			log.Fatal("Password required for encryption")
		}
		ensureNotOverwrite(*output, *force)

		info, err := os.Stat(*input)
		if err != nil {
			log.Fatal("Input stat failed:", err)
		}

		if info.IsDir() {
			// Create a temporary zip of the folder
			tmp, err := os.CreateTemp("", "securezip_*.zip")
			if err != nil {
				log.Fatal("Failed to create temp file:", err)
			}
			tmpPath := tmp.Name()
			tmp.Close()
			defer os.Remove(tmpPath)

			if err := Zip(*input, tmpPath); err != nil {
				log.Fatal("Failed to zip folder:", err)
			}
			if err := EncryptFile(tmpPath, *output, *password); err != nil {
				log.Fatal("Encryption failed:", err)
			}
		} else {
			if err := EncryptFile(*input, *output, *password); err != nil {
				log.Fatal("Encryption failed:", err)
			}
		}
		fmt.Println("Encryption successful:", *output)

	case "decrypt":
		if *password == "" {
			log.Fatal("Password required for decryption")
		}

		// Decrypt to a temporary file first
		tmp, err := os.CreateTemp("", "securezip_dec_*")
		if err != nil {
			log.Fatal("Failed to create temp file:", err)
		}
		tmpPath := tmp.Name()
		tmp.Close()
		defer os.Remove(tmpPath)

		if err := DecryptFile(*input, tmpPath, *password); err != nil {
			log.Fatal("Decryption failed:", err)
		}

		// Detect ZIP by looking at the first two magic bytes: 'P' 'K'
		fh, err := os.Open(tmpPath)
		if err != nil {
			log.Fatal("Failed to open decrypted temp file:", err)
		}
		header := make([]byte, 4)
		n, _ := fh.Read(header)
		fh.Close()
		isZip := n >= 2 && header[0] == 0x50 && header[1] == 0x4B

		if isZip {
			// Option A behavior: always extract into target folder (create output dir if needed)
			// If output exists and is a file and not forced, error
			if fi, err := os.Stat(*output); err == nil && !fi.IsDir() && !*force {
				log.Fatalf("Output path exists and is a file. Use -force to overwrite: %s", *output)
			}
			if err := os.MkdirAll(*output, 0o755); err != nil {
				log.Fatal("Failed to create output directory:", err)
			}
			if err := UnZip(tmpPath, *output); err != nil {
				log.Fatal("Failed to unzip decrypted archive:", err)
			}
			fmt.Println("Decryption and extraction successful:", *output)
			return
		}

		// Otherwise treat decrypted content as a single file
		// If output points to an existing directory, write file with basename of input
		outPath := *output
		if fi, err := os.Stat(*output); err == nil && fi.IsDir() {
			// derive a sensible filename from input (strip extension)
			base := filepath.Base(*input)
			ext := filepath.Ext(base)
			name := strings.TrimSuffix(base, ext)
			outPath = filepath.Join(*output, name)
		} else {
			// if the parent dir doesn't exist, create it
			parent := filepath.Dir(*output)
			if err := os.MkdirAll(parent, 0o755); err != nil {
				log.Fatal("Failed to create parent directory for output:", err)
			}
		}

		if _, err := os.Stat(outPath); err == nil && !*force {
			log.Fatalf("Output file already exists. Use -force to overwrite: %s", outPath)
		}

		outFile, err := os.Create(outPath)
		if err != nil {
			log.Fatal("Failed to create output file:", err)
		}
		defer outFile.Close()

		tmpFile, err := os.Open(tmpPath)
		if err != nil {
			log.Fatal("Failed to open temp decrypted file:", err)
		}
		defer tmpFile.Close()

		if _, err := io.Copy(outFile, tmpFile); err != nil {
			log.Fatal("Failed to write decrypted content:", err)
		}

		fmt.Println("Decryption successful:", outPath)

	default:
		log.Fatal("Unknown mode:", *mode)
	}
}

// ensureNotOverwrite fails if the target exists and force is false.
func ensureNotOverwrite(path string, force bool) {
	if _, err := os.Stat(path); err == nil && !force {
		log.Fatalf("Output already exists: %s (use -force to overwrite)", path)
	}
}
