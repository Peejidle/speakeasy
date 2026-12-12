package main

// TODO: Enable/Disable mods using os.Rename, applying rename rule in revers
// TODO: Configuration library path
// TODO: One function that loops once and retunrs structured info about every mod and prints that list for togMod to then read the slot numbers directly
import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

var library = "/media/peteru/games/SteamLibrary/"

type Mod struct {
	SlotNum      int
	OriginalName string
	ModID        int
}

func main() {
	fmt.Println(loadMods())
	modName := flag.String("m", "", "A mods name")
	flag.Parse()

	if err := sortDir(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if err := togMod(*modName); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// findDir handles finding the users addons file path
func findDir() string {
	path := filepath.Join(library, "steamapps", "common", "Deadlock", "game", "citadel", "addons")
	return path
}

// readDir calles findDir to read its contents and assigns those contents to entries
func readDir() ([]os.DirEntry, error) {
	entries, err := os.ReadDir(findDir())
	if err != nil {
		return nil, fmt.Errorf("reading addons folder: %w", err)
	}
	return entries, nil
}

// sortDir lists the mods in the addons folder and reports whether each is enabled
func sortDir() error {
	entries, err := readDir()
	if err != nil {
		return fmt.Errorf("listing mods: %w", err)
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
	return nil
}

// takenSlots checks mod list for used slots and passess that slice to togMod
func takenSlots() ([]int, error) {
	entries, err := readDir()
	if err != nil {
		return nil, fmt.Errorf("finding taken slots: %w", err)
	}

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
	return pakNums, nil
}

// togMod renames selected mod into the next free slot. Returns an error when modName is empty.
func togMod(modName string) error {
	if modName == "" {
		return errors.New("-m mod flag cannot be empty, please specify a mod to edit")
	}
	taken, err := takenSlots()
	if err != nil {
		return err
	}
	i := 1
	for ; slices.Contains(taken, i); i++ {
	}
	fmt.Println(i)

	newName := fmt.Sprintf("pak%02d_dir.vpk", i)
	fmt.Println(newName)

	oldPath := filepath.Join(findDir(), modName)
	newPath := filepath.Join(findDir(), newName)

	err = os.Rename(oldPath, newPath)
	if err != nil {
		return fmt.Errorf("enabling mod: %w", err)
	}

	return nil
}

// loadMods checks if .speakeasy.json exists and unmarshals it if it does and returns that
func loadMods() ([]Mod, error) {
	path := filepath.Join(findDir(), ".speakeasy.json")

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading file path: %w", err)
	}

	var result []Mod
	if err = json.Unmarshal(data, &result); err != nil {
		return result, fmt.Errorf("unmarshaling data: %w", err)
	}
	return result, nil
}
