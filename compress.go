package main

import (
	"archive/zip"   //Provides tools to create or read ZIP files
	"io"    //Used to copy data from the original file into the ZIP archive.
	"os"    // open files, read file info, and create new files
	"path/filepath"   //walk through directories, and build correct file paths on any OS.
)

func Zip(src string, des string) error{

	//Makes a new empty .zip file on disk

	zipFile, err := os.Create(des)
	if err != nil {
		return err
	}
	defer zipFile.Close()


	//A zip writer is an object provided by Go's archive/zip package that lets you create files inside a ZIP archive.

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if  err != nil {
			return err
		}

		// Create header based on file info
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}

		// Make the ZIP entry path relative (keeps folder structure)
		header.Name, _ = filepath.Rel(filepath.Dir(src), path)

		// If it's a folder, add trailing slash
		if info.IsDir() {
			header.Name += "/"
			_, err = zipWriter.CreateHeader(header)
			return err
		}

		// Create file entry
		writer, err := zipWriter.CreateHeader(header)
		if err != nil {
			return err
		}

		// Copy file contents
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		_, err = io.Copy(writer, file)
		return err
	})
}


func UnZip(zipPath string, des string) error{
	
	//open the zip archive 
	zipReader, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}

	defer zipReader.Close() //close the archive once everything done


	// loop through each entry in the ZIP
	// zipReader.File is a slice containing all files/folders in the zip 
	//f is one entry from that slice

	for _, f := range zipReader.File {


		//build the full path for where this entry should go
		fullPath := filepath.Join(des, f.Name)


		//if entry is a folder, create it

		if f.FileInfo().IsDir(){
			err := os.MkdirAll (fullPath, f.Mode()) //create folder and parents 

			if err != nil {
				return err
			}
			continue //move to the next entry
		}

		// if entry is a file
		// ensure the folder for this file exits

		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			return err
		}

		//create file on disk
		outFile, err := os.OpenFile(fullPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())

		if err != nil {
			return err
		}

		// open the zip entry for reading 
		rc, err := f.Open()
		if err != nil {
			outFile.Close()
			return err
		}

		// copy bytes from zip entry to the new file
		_, err = io.Copy(outFile, rc)

		//close everything properly - FIXED: close in correct order
		rc.Close()
		outFile.Close()

		if err != nil {
			return err
		}

	}

	return nil //success

}