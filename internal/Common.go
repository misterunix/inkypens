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

type Pens struct {
	ID           int64   `db:"id"`
	Brand        string  `db:"brand"`
	Model        string  `db:"model"`
	Nib          string  `db:"nib"`
	BaseMaterial string  `db:"base_material"`
	BodyMaterial string  `db:"body_material"`
	ClipType     string  `db:"clip_type"`
	Location     string  `db:"location"`
	Description  string  `db:"description"`
	Pos          string  `db:"pos"`
	Cost         float32 `db:"cost"`
	Inked        bool    `db:"inked"`
	InkID        int64   `db:"ink_id"`
}

type Inks struct {
	ID          int64   `db:"id"`
	Brand       string  `db:"brand"`
	ColorName   string  `db:"color_name"`
	ColorCode   string  `db:"color_code"`
	Shimmer     bool    `db:"shimmer"`
	Shading     bool    `db:"shading"`
	Waterproof  bool    `db:"waterproof"`
	Archival    bool    `db:"archival"`
	Properties  string  `db:"properties"`
	Location    string  `db:"location"`
	Description string  `db:"description"`
	Pos         string  `db:"pos"`
	Cost        float32 `db:"cost"`
	InkyPens    bool    `db:"inkypens"`
}

var schemapens = `CREATE TABLE pens (
    id integer PRIMARY KEY AUTOINCREMENT,
	brand text NOT NULL,
	model text NOT NULL,
	nib text NOT NULL,
	base_material text NOT NULL,
	body_material text NOT NULL,
	clip_type text NOT NULL,
	location text NOT NULL,
	description text NOT NULL,
	pos text NOT NULL,
	cost real NOT NULL,
	inked boolean NOT NULL,
	ink_id integer NOT NULL
    );`

var schemainks = `CREATE TABLE inks (
	id integer PRIMARY KEY AUTOINCREMENT,
	brand text NOT NULL,
	color_name text NOT NULL,
	color_code text NOT NULL,
	shimmer boolean NOT NULL,
	shading boolean NOT NULL,
	waterproof boolean NOT NULL,
	archival boolean NOT NULL,
	properties text NOT NULL,
	location text NOT NULL,
	description text NOT NULL,
	pos text NOT NULL,
	cost real NOT NULL,
	inkypens boolean NOT NULL
    );`

var checkpenstable = `SELECT name FROM sqlite_master WHERE type='table' AND name='pens';`
var checkinkstable = `SELECT name FROM sqlite_master WHERE type='table' AND name='inks';`
