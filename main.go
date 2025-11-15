package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jareddarkweb/Subjacked/subjack"
)

func main() {
	// Determine default fingerprint path next to the executable
	execPath, err := os.Executable()
	if err != nil {
		fmt.Println("Error finding executable path:", err)
		os.Exit(1)
	}
	execDir := filepath.Dir(execPath)
	defaultConfig := filepath.Join(execDir, "fingerprints.json")

	o := subjack.Options{}

	flag.StringVar(&o.Domain, "d", "", "Domain to scan.")
	flag.StringVar(&o.Wordlist, "w", "", "Path to wordlist.")
	flag.IntVar(&o.Threads, "t", 10, "Number of concurrent threads.")
	flag.IntVar(&o.Timeout, "timeout", 10, "Connection timeout in seconds.")
	flag.BoolVar(&o.Ssl, "ssl", false, "Force HTTPS connections.")
	flag.BoolVar(&o.All, "a", false, "Probe all URLs, not only CNAME-identified URLs.")
	flag.BoolVar(&o.Verbose, "v", false, "Verbose mode.")
	flag.StringVar(&o.Output, "o", "", "Write output to file (json supported).")
	flag.StringVar(&o.Config, "c", defaultConfig, "Path to fingerprint config file.")
	flag.BoolVar(&o.Manual, "m", false, "Flag dead records that still have valid CNAMEs.")

	flag.Parse()

	flag.Usage = func() {
		fmt.Printf("Usage of %s:\n", os.Args[0])
		flag.PrintDefaults()
	}

	if flag.NFlag() == 0 {
		flag.Usage()
		os.Exit(1)
	}

	subjack.Process(&o)
}
