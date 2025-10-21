package main

import (
	_ "embed"
	"fmt"
	"inkypens/internal"
	"os"
	"path"
)

//go:embed templates/penview.html
var penviewTemplate string

func main() {
	fmt.Println("Hello, Inkypens!")
	fmt.Println("Version:", internal.VERSION)
	fmt.Println("Copyright:", internal.APP_COPYRIGHT)
	fmt.Println("Author:", internal.APP_AUTHOR)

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

}
