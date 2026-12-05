package main

// TODO: Enable/Disable mods using os.Rename, applying rename rule in revers
// TODO: Configuration library path
// TODO: One function that loops once and retunrs structured info about every mod and prints that list for togMod to then read the slot numbers directly
import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

var library = "/media/peteru/games/SteamLibrary/"

func main() {
	sortDir()
	takenSlots()
	togMod()
}

// findDir handles finding the users addons file path
func findDir() string {
	path := filepath.Join(library, "steamapps", "common", "Deadlock", "game", "citadel", "addons")
	return path
}

// readDir calles findDir to read its contents and assigns those contents to entries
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

// takenSlots checks mod list for used slots and passess that slice to togMod
func takenSlots() []int {
	entries := readDir()

	var pakNums []int

	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "pak") {
			a := strings.TrimPrefix(entry.Name(), "pak")
			b := strings.TrimSuffix(a, "_dir.vpk")
			i, err := strconv.Atoi(b)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			pakNums = append(pakNums, i)
		}
	}
	return pakNums
}

// togMod loops over the taken slots and finds the first one that is free
func togMod() {
	taken := takenSlots()
	i := 1

	for ; slices.Contains(taken, i); i++ {
	}
	fmt.Println(i)
}
