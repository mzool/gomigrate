package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// start is the app entry point
func start() {
	fmt.Println("Postgresql Migration Tool")
	fmt.Println()
	fmt.Println("What you want to do:")
	fmt.Println("1. Apply migrations")
	fmt.Println("2. Show status")
	fmt.Println("3. Ping database")
	fmt.Println("4. Usage")
	fmt.Println("5. Exit")
	fmt.Println()
	fmt.Print("Choose an option: ")
}

// usage print how user can use this app
func usage() {
	fmt.Println("Usage:\n1-Go to gomigrate.json and fill the data(use relative path like interal/db/migrations)\n2-Create your migrations and seeds files\n3-Run the cli")
	fmt.Println("* do not change any migration file after migration, create new only.")
}

// getOption control app flow
func getOption(choice int) {
	switch choice {
	case 1:
		fmt.Println("Applying migrations...")
		migrate()

	case 2:
		showStatus()
	case 3:
		connectDB(true)
	case 4:
		usage()
	case 5:
		fmt.Println("Goodbye!")

	default:
		fmt.Println("Invalid option")
	}
}

// initiate create the setting file
func init() {
	currentPath, err = os.Getwd()
	if err != nil {
		panic(err)
	}
	settingPath = filepath.Join(currentPath, "gomigrate.json")
	// if gomigrate.json exist or not
	_, err = os.Stat(settingPath)

	if err != nil {

		data := `{
    "dburl":"",
    "migrations_dir":"",
    "seeds_dir":""
}`
		// write the gomigrate.json file empty
		err = os.WriteFile(settingPath, []byte(data), 0755)
		if err != nil {
			panic(err)
		}
		fmt.Println("gomigrate.json file created, please fill it with data then run this app again.")
		os.Exit(0)
	}
	// file is exist check if data filled
	data, err := os.ReadFile(settingPath)
	if err != nil {
		panic(err)
	}
	err = json.Unmarshal(data, &projectSettings)
	if err != nil {
		panic(err)
	}
	// if database url and migration path exist no error else error
	if projectSettings.DBURL == "" || projectSettings.MigrationsDir == "" {
		panic("dburl and migrations_dir are required")

	}

	// if the provided paths are not correct
	_, err = os.Stat(filepath.Join(currentPath, projectSettings.MigrationsDir))
	if err != nil {
		panic(err)
	}
	if projectSettings.SeedsDir != "" {
		_, err = os.Stat(filepath.Join(currentPath, projectSettings.SeedsDir))
		if err != nil {
			panic(err)
		}
	}
}
