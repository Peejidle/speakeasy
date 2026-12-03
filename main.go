package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

var library = "/media/peteru/games/SteamLibrary/"

func main() {
	entries, err := os.ReadDir(findDir())
	if err != nil {
		log.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "pak") {
			fmt.Printf("%s: Is enabled\n", entry.Name())
		} else {
			if strings.HasSuffix(entry.Name(), "vpk") {
				fmt.Printf("%s: Is not enabled\n", entry.Name())
			}
		}
	}
}

func findDir() string {
	path := filepath.Join(library, "steamapps", "common", "Deadlock", "game", "citadel", "addons")
	return path
}
