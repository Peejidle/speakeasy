package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

var library = "/media/peteru/games/SteamLibrary/"

func main() {
	entries, err := os.ReadDir(findDir())
	if err != nil {
		log.Fatal(err)
	}
	for _, entry := range entries {
		fmt.Println(entry.Name(), entry.IsDir())
	}
}

func findDir() string {
	path := filepath.Join(library, "steamapps", "common", "Deadlock", "game", "citadel", "addons")
	return path
}
