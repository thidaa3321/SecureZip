# SecureZip

SecureZip is a command-line tool for securely compressing, encrypting, and decrypting files and folders. It combines ZIP compression with AES-256-GCM authenticated encryption and Argon2id key derivation, providing a reliable way to protect sensitive data during storage or transfer.

## Short Description

SecureZip automates secure file handling by compressing files or folders into ZIP archives, encrypting them using AES-256-GCM and Argon2id, and decrypting them while automatically restoring folder structures. It eliminates the need to manually zip before encrypting and safely handles temporary files and overwrite protection.

## Installation and Setup

Requirements:

* Go version 1.20 or newer
* Supported operating systems: Windows, macOS, Linux

Install dependencies:
```
go get golang.org/x/crypto/argon2
```

Build the program:

```
go build -o securezip main.go compress.go crypto.go
```

Run without building:

```
go run main.go compress.go crypto.go -mode <mode> -in <input> -out <output> [-pass <password>]
```

## Usage Examples

Basic syntax:

```
securezip -mode <zip|unzip|encrypt|decrypt> -in <input> -out <output> [-pass <password>] [-force]
```

Compress a folder:

```
./securezip -mode zip -in ./Documents -out archive.zip
```

Extract a ZIP file:

```
./securezip -mode unzip -in archive.zip -out ./extracted
```

Encrypt a folder:

```
./securezip -mode encrypt -in ./photos -out photos.sec -pass "MyPassword123"
```

Decrypt to a folder:

```
./securezip -mode decrypt -in photos.sec -out ./photos_dec -pass "MyPassword123"
```

Force overwrite an existing output:

```
./securezip -mode encrypt -in ./folder -out folder.sec -pass "pw" -force
```

## Dependencies and Libraries Used

### Go Standard Library:
* **archive/zip** - ZIP compression and extraction
* **crypto/aes** - AES-256 encryption
* **crypto/cipher** - GCM authenticated encryption mode
* **crypto/rand** - Cryptographically secure random generation
* **flag** - Command-line argument parsing
* **fmt, log** - Output and error logging
* **io, os** - File I/O operations
* **path/filepath** - Cross-platform path handling
* **strings, errors** - String manipulation and error handling

### External Dependencies:
* **golang.org/x/crypto/argon2** - Argon2id key derivation function for password-based encryption

## Summary

SecureZip provides a secure, efficient, and automated workflow for compressing and encrypting files and folders. With AES-256-GCM encryption, Argon2id password protection, and smart temporary file handling, it is designed for practical use and demonstrates secure cryptographic file processing.
