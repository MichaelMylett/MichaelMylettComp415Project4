package main

import (
	"MichaelMylettComp415Project4/GUIFiles"
	"MichaelMylettComp415Project4/databaseFiles"
	//_ "embed"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

//var embeddedDemoDB []byte

func main() {
	//databaseFiles.CreateAndWriteDatabase() //comment out this line when the database is already in databaseFiles
	/*database, err := sql.Open("sqlite3", "Demo.db") // the database opening system did not work the way it did last time, but while troubleshooting with online resources I figured out the solution below
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()*/
	database, cleanup, err := databaseFiles.OpenEmbeddedDatabase()
	if err != nil {
		log.Fatal(err)
	}
	defer cleanup()

	GUIFiles.StartupGUI(database)
}
