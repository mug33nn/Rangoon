package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"rangoon/internal/generator"
	"rangoon/internal/transport"
)

func main() {
	var (
		goos          = flag.String("goos", "", "target GOOS")
		goarch        = flag.String("goarch", "", "target GOARCH")
		url           = flag.String("url", "", "Mythic callback URL")
		sleep         = flag.String("sleep", "10", "sleep interval in seconds")
		jitter        = flag.String("jitter", "20", "jitter percent")
		transportType = flag.String("transport", transport.TypeMythicHTTP, "transport type")
		payloadUUID   = flag.String("payload-uuid", "", "Mythic payload UUID")
		out           = flag.String("out", "", "output payload path")
	)
	flag.Parse()

	if *payloadUUID == "" {
		fatalf("-payload-uuid is required")
	}
	if *url == "" {
		fatalf("-url is required")
	}
	if *out == "" {
		fatalf("-out is required")
	}

	opts := generator.Options{
		GOOS:              *goos,
		GOARCH:            *goarch,
		URL:               *url,
		Sleep:             *sleep,
		Jitter:            *jitter,
		TransportType:     *transportType,
		MythicPayloadUUID: *payloadUUID,
		OutDir:            filepath.Dir(*out),
		OutputName:        filepath.Base(*out),
	}
	res, err := generator.Build(opts)
	if err != nil {
		fatalf("%v", err)
	}
	fmt.Println(res.Path)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
