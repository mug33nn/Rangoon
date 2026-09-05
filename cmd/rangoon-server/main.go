package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"rangoon/internal/appconfig"
	"rangoon/internal/console"
	"rangoon/internal/operatorapi"
	"rangoon/internal/operatorhttp"
	"rangoon/internal/operatorlocal"
	"rangoon/internal/operatorstore"
	"rangoon/internal/server"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	configPath := flag.String("config", "", "JSON server config file")
	addr := flag.String("addr", "", "listen address")
	listenerURL := flag.String("listener-url", "", "public URL baked into payloads for the default listener")
	apiAddr := flag.String("api-addr", "", "operator API listen address")
	noAPI := flag.Bool("no-api", false, "disable operator API")
	noConsole := flag.Bool("no-console", false, "run without embedded console")
	noListener := flag.Bool("no-listener", false, "start without the default beacon listener")
	noRestoreListeners := flag.Bool("no-restore-listeners", false, "do not restore saved beacon listeners from state")
	operatorPassword := flag.String("operator-password", "", "set/rotate operator API password for /api/login")
	stateDir := flag.String("state", "", "directory for PSK and TLS material")
	tlsHosts := flag.String("tls-hosts", "", "comma-separated DNS names/IPs for generated TLS certificate SANs")
	rotateTLS := flag.Bool("rotate-tls", false, "regenerate server.crt/server.key using current TLS SANs")
	flag.Parse()

	cfg, err := appconfig.LoadServerConfig(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "config load failed:", err)
		os.Exit(1)
	}
	if *addr != "" {
		cfg.ListenerAddr = *addr
		if *listenerURL == "" {
			cfg.ListenerURL = publicURLForBind(*addr)
		}
	}
	if *listenerURL != "" {
		cfg.ListenerURL = *listenerURL
	}
	if *apiAddr != "" {
		cfg.APIAddr = *apiAddr
	}
	if *stateDir != "" {
		cfg.StateDir = *stateDir
	}
	if *tlsHosts != "" {
		cfg.TLSHosts = splitCSV(*tlsHosts)
	}
	if *rotateTLS {
		cfg.RotateTLS = true
	}
	if *noAPI {
		cfg.APIEnabled = false
	}
	if *noConsole {
		cfg.Console = false
	}
	if *noListener {
		cfg.ListenerEnabled = false
	}

	psk, err := server.LoadOrCreateState(cfg.StateDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "state init failed:", err)
		os.Exit(1)
	}
	if cfg.RotateTLS {
		if _, err := server.LoadOrCreateCertWithHosts(cfg.StateDir, cfg.TLSHosts, true); err != nil {
			fmt.Fprintln(os.Stderr, "TLS state init failed:", err)
			os.Exit(1)
		}
		cfg.RotateTLS = false
	}

	srv := server.New(psk)
	store, err := operatorstore.Open(cfg.StateDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "operator store failed:", err)
		os.Exit(1)
	}
	op := operatorlocal.NewWithOptions(srv, store, operatorlocal.Options{
		Context:      ctx,
		StateDir:     cfg.StateDir,
		ListenerAddr: cfg.ListenerAddr,
		TLSHosts:     cfg.TLSHosts,
		RotateTLS:    cfg.RotateTLS,
	})
	serverErrs := make(chan error, 2)
	serverCount := 0

	if !*noRestoreListeners {
		for _, err := range op.RestoreListeners() {
			fmt.Fprintln(os.Stderr, "listener restore failed:", err)
		}
	}

	if cfg.ListenerEnabled && !hasListener(op.Listeners(), "default") {
		if err := op.AddListener("default", cfg.ListenerAddr, cfg.ListenerURL); err != nil {
			fmt.Fprintln(os.Stderr, "listener startup failed:", err)
			os.Exit(1)
		}
	}

	if cfg.APIEnabled {
		token, err := operatorhttp.LoadOrCreateToken(cfg.StateDir)
		if err != nil {
			fmt.Fprintln(os.Stderr, "operator token failed:", err)
			os.Exit(1)
		}
		passwordAuth, err := operatorhttp.LoadPasswordAuth(cfg.StateDir)
		if err != nil {
			fmt.Fprintln(os.Stderr, "operator password failed:", err)
			os.Exit(1)
		}
		if *operatorPassword != "" {
			passwordAuth, err = operatorhttp.SetPasswordAuth(cfg.StateDir, *operatorPassword)
			if err != nil {
				fmt.Fprintln(os.Stderr, "operator password failed:", err)
				os.Exit(1)
			}
		}
		api := operatorhttp.New(op, token, passwordAuth)
		apiReady := make(chan error, 1)
		serverCount++
		go func() {
			serverErrs <- api.ServeWithTLSHostsContext(ctx, cfg.APIAddr, cfg.StateDir, cfg.TLSHosts, false, apiReady)
		}()
		if err := <-apiReady; err != nil {
			fmt.Fprintln(os.Stderr, "operator API startup failed:", err)
			os.Exit(1)
		}
		exitIfServerFailed(serverErrs)
		authMode := "token-file"
		if passwordAuth != nil {
			authMode = "password or token-file"
		}
		fmt.Fprintf(os.Stderr, "operator API: https://%s (auth: %s, token: %s)\n", cfg.APIAddr, authMode, filepath.Join(cfg.StateDir, "operator-token"))
	}

	if !cfg.Console {
		select {
		case <-ctx.Done():
			fmt.Fprintln(os.Stderr, "\nshutting down...")
			if err := op.StopAllListeners(6 * time.Second); err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
			if err := waitForServers(serverErrs, serverCount); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		case err := <-serverErrs:
			if stopErr := op.StopAllListeners(6 * time.Second); stopErr != nil {
				fmt.Fprintln(os.Stderr, stopErr)
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, "server error:", err)
				os.Exit(1)
			}
			return
		}
	}
	console.Run(op, cfg.ListenerAddr)
	if err := op.StopAllListeners(6 * time.Second); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}

func exitIfServerFailed(errs <-chan error) {
	select {
	case err := <-errs:
		if err != nil {
			fmt.Fprintln(os.Stderr, "server startup failed:", err)
			os.Exit(1)
		}
	default:
	}
}

func waitForServers(errs <-chan error, count int) error {
	timeout := time.After(6 * time.Second)
	for i := 0; i < count; i++ {
		select {
		case err := <-errs:
			if err != nil {
				return fmt.Errorf("server shutdown failed: %w", err)
			}
		case <-timeout:
			return fmt.Errorf("server shutdown timed out")
		}
	}
	return nil
}

func hasListener(listeners []operatorapi.Listener, name string) bool {
	for _, listener := range listeners {
		if listener.Name == name && listener.Status != "stopped" && listener.Status != "failed" {
			return true
		}
	}
	return false
}

func splitCSV(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func publicURLForBind(bindAddr string) string {
	host, port, err := net.SplitHostPort(bindAddr)
	if err != nil {
		return "https://" + bindAddr
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return "https://" + net.JoinHostPort(host, port)
}
