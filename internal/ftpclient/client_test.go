package ftpclient_test

import (
	"bytes"
	"strings"
	"testing"

	"smpt_ftp/internal/ftpclient"
	"smpt_ftp/internal/testserver"
)

func testFiles() map[string][]byte {
	return map[string][]byte{
		"readme.txt": []byte("This is a test FTP file.\r\nFTP laboratory work.\r\n"),
		"test.txt":   []byte("test file\r\n"),
		"data.csv":   []byte("id,name\r\n1,one\r\n2,two\r\n"),
	}
}

func TestListAndRetrieve(t *testing.T) {
	server, err := testserver.StartFTP(testFiles())
	if err != nil {
		t.Fatal(err)
	}

	defer server.Close()

	client, err := ftpclient.Dial(server.Addr())
	if err != nil {
		t.Fatal(err)
	}

	defer client.Close()

	if err := client.Login("anonymous", "anonymous"); err != nil {
		t.Fatalf("login: %v", err)
	}

	entries, err := client.List("")
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	listing := strings.Join(entries, "\n")

	for _, name := range []string{"readme.txt", "test.txt", "data.csv"} {
		if !strings.Contains(listing, name) {
			t.Errorf("listing does not contain %q:\n%s", name, listing)
		}
	}

	data, err := client.Retrieve("readme.txt")
	if err != nil {
		t.Fatalf("retrieve: %v", err)
	}

	if !bytes.Equal(data, testFiles()["readme.txt"]) {
		t.Errorf("downloaded data = %q, want %q", data, testFiles()["readme.txt"])
	}

	if err := client.Quit(); err != nil {
		t.Fatalf("quit: %v", err)
	}
}

func TestLoginRejected(t *testing.T) {
	server, err := testserver.StartFTP(testFiles(), testserver.FTPOptions{
		User:     "student",
		Password: "secret",
	})
	if err != nil {
		t.Fatal(err)
	}

	defer server.Close()

	client, err := ftpclient.Dial(server.Addr())
	if err != nil {
		t.Fatal(err)
	}

	defer client.Close()

	if err := client.Login("anonymous", "anonymous"); err == nil {
		t.Fatal("login with wrong credentials succeeded, want an error")
	}
}

func TestRetrieveMissingFile(t *testing.T) {
	server, err := testserver.StartFTP(testFiles())
	if err != nil {
		t.Fatal(err)
	}

	defer server.Close()

	client, err := ftpclient.Dial(server.Addr())
	if err != nil {
		t.Fatal(err)
	}

	defer client.Close()

	if err := client.Login("anonymous", "anonymous"); err != nil {
		t.Fatalf("login: %v", err)
	}

	if _, err := client.Retrieve("missing.txt"); err == nil {
		t.Fatal("retrieving a missing file succeeded, want an error")
	}
}
