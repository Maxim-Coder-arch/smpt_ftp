package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jlaffaye/ftp"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:2121", "FTP server address")
	user := flag.String("user", "anonymous", "FTP user name")
	password := flag.String("password", "anonymous", "FTP password")
	listPath := flag.String("list", "", "remote directory to list")
	file := flag.String("file", "", "remote file to download, prompted when empty")
	outDir := flag.String("out", ".", "local output directory")
	flag.Parse()

	if err := run(*addr, *user, *password, *listPath, *file, *outDir); err != nil {
		fmt.Fprintln(os.Stderr, "ftp library:", err)
		os.Exit(1)
	}
}

func run(addr, user, password, listPath, file, outDir string) error {
	client, err := ftp.Dial(addr, ftp.DialWithTimeout(10*time.Second))
	if err != nil {
		return err
	}

	defer client.Quit()

	if err := client.Login(user, password); err != nil {
		return err
	}

	entries, err := client.List(listPath)
	if err != nil {
		return err
	}

	fmt.Println("directory listing:")

	for _, entry := range entries {
		fmt.Printf("  %s (%d bytes)\n", entry.Name, entry.Size)
	}

	name := file
	if name == "" {
		name, err = prompt("file to download [readme.txt]: ")
		if err != nil {
			return err
		}
	}

	if name == "" {
		name = "readme.txt"
	}

	response, err := client.Retr(name)
	if err != nil {
		return err
	}

	defer response.Close()

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	path := filepath.Join(outDir, filepath.Base(name))

	out, err := os.Create(path)
	if err != nil {
		return err
	}

	defer out.Close()

	written, err := io.Copy(out, response)
	if err != nil {
		return err
	}

	fmt.Printf("downloaded %s (%d bytes) to %s\n", name, written, path)

	return nil
}

func prompt(text string) (string, error) {
	fmt.Print(text)

	reader := bufio.NewReader(os.Stdin)

	line, err := reader.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}

	return strings.TrimSpace(line), nil
}
