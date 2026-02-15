package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/bordbar/bordbar/internal/client"
	"github.com/bordbar/bordbar/internal/config"
	"github.com/bordbar/bordbar/internal/server"
	"github.com/bordbar/bordbar/internal/utils"
)

var version = "dev"

func main() {
	configPath := flag.String("c", "", "path to config file")
	showVersion := flag.Bool("v", false, "show version")
	flag.Parse()

	if *showVersion {
		fmt.Printf("BordBar %s\n", version)
		os.Exit(0)
	}

	if *configPath == "" {
		fmt.Fprintln(os.Stderr, "usage: bordbar -c <config.yaml>")
		os.Exit(1)
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	utils.SetLogLevel(cfg.Logging.Level)
	utils.Info("BordBar %s starting in %s mode", version, cfg.Mode)

	switch cfg.Mode {
	case "server":
		srv, err := server.New(cfg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "server init error: %v\n", err)
			os.Exit(1)
		}
		if err := srv.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "server error: %v\n", err)
			os.Exit(1)
		}
	case "client":
		cli, err := client.New(cfg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "client init error: %v\n", err)
			os.Exit(1)
		}
		if err := cli.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "client error: %v\n", err)
			os.Exit(1)
		}
	}
}
