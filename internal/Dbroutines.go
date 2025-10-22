package internal

import (
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"
)

func InitDB(dataSourceName string) error {
	var err error

	pragma := "?_pragma=foreign_keys(1)&_journal_mode=WAL&synchronous=NORMAL"
	dsn := dataSourceName + pragma

	Sql.DB, err = sqlx.Open("sqlite", dsn)
	if err != nil {
		return err
	}
	return PingDB()
}

func CloseDB() error {
	err := Sql.DB.Close()
	if err != nil {
		return err
	}
	return nil
}

func PingDB() error {
	err := Sql.DB.Ping()
	if err != nil {
		return err
	}
	return nil
}

// checktables ensures that the required tables exist in the database
// and creates them if they do not exist.
func CheckTables() error {

	// execute and check pens table
	sr, err := Sql.DB.Query(checkpenstable)
	if err != nil {
		return err
	}
	defer sr.Close()

	// if no rows, table does not exist, create it
	if !sr.Next() {
		_, err := Sql.DB.Exec(schemapens)
		if err != nil {
			return errors.New(schemapens + "\n" + err.Error()) // return if still error
		}
	}

	// execute and check inks table
	sr2, err := Sql.DB.Query(checkinkstable)
	if err != nil {
		return err
	}
	defer sr2.Close()

	// if no rows, table does not exist, create it
	if !sr2.Next() {
		_, err := Sql.DB.Exec(schemainks)
		if err != nil {
			return errors.New(schemainks + "\n" + err.Error()) // return if still error
		}
	}

	return nil
}

func DropTables() error {
	fmt.Println("Dropping existing tables...")
	_, err := Sql.DB.Exec("DROP TABLE IF EXISTS pens;")
	if err != nil {
		return err
	}
	_, err = Sql.DB.Exec("DROP TABLE IF EXISTS inks;")
	if err != nil {
		return err
	}
	return nil
}
