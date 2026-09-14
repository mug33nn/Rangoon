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
		cryptoType    = flag.String("crypto-type", "none", "Mythic agent crypto: none or aes256_hmac")
		encKey        = flag.String("enc-key", "", "base64 AES-256 key for aes256_hmac (from Mythic)")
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
	switch *cryptoType {
	case "none":
		if *encKey != "" {
			fatalf("-enc-key must be empty when -crypto-type is none")
		}
	case "aes256_hmac":
		if *encKey == "" {
			fatalf("-enc-key is required when -crypto-type is aes256_hmac")
		}
	default:
		fatalf("-crypto-type must be none or aes256_hmac, got %q", *cryptoType)
	}

	opts := generator.Options{
		GOOS:              *goos,
		GOARCH:            *goarch,
		URL:               *url,
		Sleep:             *sleep,
		Jitter:            *jitter,
		TransportType:     *transportType,
		MythicPayloadUUID: *payloadUUID,
		MythicCryptoType:  *cryptoType,
		MythicEncKey:      *encKey,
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
