package main

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: sever <work>")
	}

	var name string
	switch os.Args[1] {
	case "work":
		name = ".claude-work"
	case "personal":
		name = "claude-personal"
	default:
		log.Fatal("usage: sever <work>")
	}

	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}

	if err := launchClaude(filepath.Join(home, name)); err != nil {
		log.Fatal(err)
	}
}

func launchClaude(dir string) error {
	cmd := exec.Command("claude")
	cmd.Env = append(os.Environ(), "CLAUDE_CONFIG_DIR="+dir)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}
