package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"smpt_ftp/internal/ftpclient"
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
		fmt.Fprintln(os.Stderr, "ftp manual:", err)
		os.Exit(1)
	}
}

func run(addr, user, password, listPath, file, outDir string) error {
	client, err := ftpclient.Dial(addr, ftpclient.WithTrace(os.Stdout))
	if err != nil {
		return err
	}

	defer client.Close()

	if err := client.Login(user, password); err != nil {
		return err
	}

	entries, err := client.List(listPath)
	if err != nil {
		return err
	}

	fmt.Println("directory listing:")

	for _, entry := range entries {
		fmt.Println(" ", entry)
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

	data, err := client.Retrieve(name)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	path := filepath.Join(outDir, filepath.Base(name))
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return err
	}

	fmt.Printf("downloaded %s (%d bytes) to %s\n", name, len(data), path)

	return client.Quit()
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
