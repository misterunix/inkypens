package main

import (
	_ "embed"
	"flag"
	"fmt"
	"inkypens/internal"
	"os"
	"path"
)

//go:embed templates/penview.html
var penviewTemplate string

//go:embed templates/w3.css
var w3css string

func main() {
	fmt.Println("Hello, Inkypens!")
	fmt.Println("Version:", internal.VERSION)
	fmt.Println("Copyright:", internal.APP_COPYRIGHT)
	fmt.Println("Author:", internal.APP_AUTHOR)

	var drop bool = false
	flag.BoolVar(&drop, "drop", false, "Drop existing tables in the database")
	flag.Parse()

	// temporary code for now
	internal.Sql.DBPath = "./data"
	internal.Sql.DBFile = "inkypens.db"
	os.MkdirAll(internal.Sql.DBPath, 0755)

	internal.Sql.DBFullPath = path.Join(internal.Sql.DBPath, internal.Sql.DBFile)

	err := internal.InitDB(internal.Sql.DBFullPath)
	if err != nil {
		fmt.Println("Error initializing database:", err)
		return
	}

	defer internal.CloseDB()

	fmt.Println("Database initialized successfully at", internal.Sql.DBFullPath)

	if drop {
		err = internal.DropTables()
		if err != nil {
			fmt.Println("Error dropping tables:", err)
			return
		}
		err := internal.CheckTables()
		if err != nil {
			fmt.Println("Error checking/creating tables:", err)
			return
		}
		fmt.Println("Tables dropped and recreated successfully.")
	} else {
		err := internal.CheckTables()
		if err != nil {
			fmt.Println("Error checking/creating tables:", err)
			return
		}
		fmt.Println("Tables checked/created successfully.")
	}

	// start the web server
	webserver()

}
