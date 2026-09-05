package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/term"

	"rangoon/internal/operatorclient"
	"rangoon/internal/tui"
)

func main() {
	apiURL := flag.String("url", "https://127.0.0.1:9443", "operator API URL")
	stateDir := flag.String("state", "server-state", "directory containing operator-token and server.crt")
	tokenFile := flag.String("token-file", "", "operator token file")
	password := flag.String("password", "", "operator API password")
	passwordFile := flag.String("password-file", "", "file containing operator API password")
	caFile := flag.String("ca", "", "operator API CA certificate")
	listenerAddr := flag.String("listener-addr", "", "fallback listener address for generate")
	name := flag.String("name", "", "operator client name shown in the server clients view")
	flag.Parse()

	tf := *tokenFile
	if tf == "" {
		tf = filepath.Join(*stateDir, "operator-token")
	}
	ca := *caFile
	if ca == "" {
		ca = filepath.Join(*stateDir, "server.crt")
	}

	token := ""
	pass := strings.TrimSpace(*password)
	if *passwordFile != "" {
		b, err := os.ReadFile(*passwordFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, "password read failed:", err)
			os.Exit(1)
		}
		pass = strings.TrimSpace(string(b))
	}
	if pass == "" {
		if b, err := os.ReadFile(tf); err == nil {
			token = strings.TrimSpace(string(b))
		}
	}
	client, err := operatorclient.New(*apiURL, token, ca)
	if err != nil {
		fmt.Fprintln(os.Stderr, "client init failed:", err)
		os.Exit(1)
	}
	client.SetUserAgent("rangoon-tui")
	client.SetName(*name)
	if token == "" {
		if pass == "" {
			var err error
			pass, err = promptPassword()
			if err != nil {
				fmt.Fprintln(os.Stderr, "password prompt failed:", err)
				os.Exit(1)
			}
		}
		if err := client.Login(pass); err != nil {
			fmt.Fprintln(os.Stderr, "login failed:", err)
			os.Exit(1)
		}
	}
	addr := client.ListenerAddr()
	if addr == "" {
		addr = *listenerAddr
	}
	if addr == "" {
		addr = "127.0.0.1:8443"
	}
	if err := tui.New(client, *apiURL, addr).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "tui failed:", err)
		os.Exit(1)
	}
}

func promptPassword() (string, error) {
	fmt.Fprint(os.Stderr, "Operator password: ")
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}
