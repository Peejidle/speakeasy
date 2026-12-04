package main

// TODO: Enable/Disable mods using os.Rename, applying rename rule in revers
// TODO: Configuration library path
import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

var library = "/media/peteru/games/SteamLibrary/"

func main() {
	sortDir()
}

// findDir handles finding the users addons file path
func findDir() string {
	path := filepath.Join(library, "steamapps", "common", "Deadlock", "game", "citadel", "addons")
	return path
}

func readDir() []os.DirEntry {
	entries, err := os.ReadDir(findDir())
	if err != nil {
		log.Fatal(err)
	}
	return entries
}

// sortDir lists the mods in the addons folder and reports whether each is enabled
func sortDir() {
	entries := readDir()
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

// // togMod handles toggling a mod on or off
// func togMod() {
// }
