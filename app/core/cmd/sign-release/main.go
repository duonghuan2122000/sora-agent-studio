// Command sign-release sinh cặp khoá Ed25519 và ký file release cho CI
// (xem U-05, .specify/specs/U-05/spec.md). Chữ ký trên digest SHA-256 của
// file — đúng cách app.Updater xác thực nội bộ (pkg/updater/verify.go).
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "-genkey" {
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		check(err)
		fmt.Println("PUBLIC_KEY_HEX=" + hex.EncodeToString(pub))
		fmt.Println("PRIVATE_KEY_HEX=" + hex.EncodeToString(priv))
		return
	}

	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: sign-release <file>   (ký, đọc khoá riêng hex từ env UPDATER_PRIVATE_KEY)")
		fmt.Fprintln(os.Stderr, "       sign-release -genkey  (sinh cặp khoá Ed25519 mới)")
		os.Exit(1)
	}

	path := os.Args[1]
	privHex := os.Getenv("UPDATER_PRIVATE_KEY")
	if privHex == "" {
		fmt.Fprintln(os.Stderr, "thiếu biến môi trường UPDATER_PRIVATE_KEY")
		os.Exit(1)
	}
	priv, err := hex.DecodeString(privHex)
	check(err)
	if len(priv) != ed25519.PrivateKeySize {
		fmt.Fprintf(os.Stderr, "UPDATER_PRIVATE_KEY sai độ dài: cần %d byte, có %d\n", ed25519.PrivateKeySize, len(priv))
		os.Exit(1)
	}

	data, err := os.ReadFile(path)
	check(err)
	digest := sha256.Sum256(data)
	sig := ed25519.Sign(ed25519.PrivateKey(priv), digest[:])
	check(os.WriteFile(path+".sig", sig, 0o644))
	fmt.Println("đã ký:", path+".sig")
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
