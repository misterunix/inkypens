/*
Copyright 2024 InkyPens Authors

Licensed under BSD-3-Clause License (the "License");

Internal packages and global variables for InkyPens application.
*/
package internal

import (
	"sync"

	_ "github.com/glebarez/go-sqlite"
	"github.com/jmoiron/sqlx"
)

const VERSION = "2025.21.01"
const APP_NAME = "InkyPens"
const APP_AUTHOR = "InkyPens Authors"
const APP_COPYRIGHT = "2024 InkyPens Authors"
const APP_LICENSE = "BSD-3-Clause"
const APP_WEBSITE = "https://inkypens.example.com"

type SqlStore struct {
	DB         *sqlx.DB
	DBPath     string
	DBFile     string
	DBFullPath string
	Hold       sync.Mutex
}

var Sql = &SqlStore{}

func InitDB(dataSourceName string) error {
	var err error
	Sql.DB, err = sqlx.Open("sqlite", dataSourceName)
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
