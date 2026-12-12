// Margina — prototipe sistem evaluasi kemampuan berpikir kritis (BAB III).
// Hanya memakai pustaka standar Go. Jalankan: go run .
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"vera/analyzer"
)

func main() {
	addr := flag.String("addr", envOr("ADDR", "127.0.0.1:8080"), "alamat dengarkan")
	data := flag.String("data", envOr("MARGINA_DATA", "data/margina.json"), "berkas data JSON")
	seed := flag.Bool("seed", true, "isi data demo bila basis data masih kosong")
	flag.Parse()

	if err := os.MkdirAll(dirOf(*data), 0o755); err != nil {
		log.Fatal(err)
	}
	st, err := OpenStore(*data)
	if err != nil {
		log.Fatal(err)
	}
	srv, err := NewServer(st, analyzer.DefaultThresholds)
	if err != nil {
		log.Fatal(err)
	}
	if *seed {
		if n, err := SeedDemo(st, srv); err != nil {
			log.Fatal(err)
		} else if n > 0 {
			fmt.Println("Data demo (sintetis) dibuat. Akun: admin@vera.test, dosen@vera.test, dosen2@vera.test, mhs01@vera.test … mhs12@vera.test; kata sandi: password")
		}
	}
	hs := &http.Server{Addr: *addr, Handler: srv, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 60 * time.Second}
	fmt.Println("Margina berjalan di http://" + *addr)
	log.Fatal(hs.ListenAndServe())
}

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func dirOf(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' {
			return p[:i]
		}
	}
	return "."
}
