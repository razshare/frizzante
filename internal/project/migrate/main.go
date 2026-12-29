package main

import (
	"context"
	"database/sql"
	"embed"
	"flag"
	"fmt"
	"log"

	"github.com/razshare/frizzante/v2/internal/project/lib/databases"
	"github.com/razshare/frizzante/v2/internal/project/lib/databases/sqlite"
	"github.com/razshare/frizzante/v2/internal/project/lib/schema"
)

//go:embed migrations
var efs embed.FS
var di = databases.MigrationDirectionUp

func main() {
	flag.Parse()
	args := flag.Args()
	lst := len(args) > 0 && args[0] == "list"
	down := len(args) > 0 && args[0] == "down"
	if down {
		di = databases.MigrationDirectionDown
		fmt.Println("migrating down")
	} else {
		fmt.Println("migrating up")
	}
	// no need to close database connection,
	// this program runs once and dies immediately
	var err error
	var con *sql.DB
	if con, err = sqlite.Connect(); err != nil {
		log.Fatal(err)
	}
	qrs := schema.New(con)
	switch true {
	case lst:
		if err = databases.ListMigrations(databases.ListMigrationsOptions{
			Efs:       efs,
			Direction: di,
			Exists: func(v string) (x bool, err error) {
				var mi []schema.Migration
				if mi, err = qrs.FindMigration(context.Background(), v); err != nil {
					return false, err
				}
				x = len(mi) > 0
				return
			},
		}); err != nil {
			log.Fatal(err)
		}
	default:
		var c int
		if err = databases.Migrate(databases.MigrateOptions{
			Efs:          efs,
			Database:     con,
			Direction:    di,
			FirstVersion: "2026_07_13T09_19_15+02_00.sql",
			Stop: func(_ string) bool {
				c++
				if di == databases.MigrationDirectionDown {
					return c > 1
				}
				return false
			},
			Add: func(v string) (err error) {
				err = qrs.AddMigration(context.Background(), v)
				return
			},
			Remove: func(v string) (err error) {
				err = qrs.RemoveMigration(context.Background(), v)
				return
			},
			Exists: func(v string) (x bool, err error) {
				var mi []schema.Migration
				if mi, err = qrs.FindMigration(context.Background(), v); err != nil {
					return false, err
				}
				x = len(mi) > 0
				return
			},
		}); err != nil {
			log.Fatal(err)
		}
	}
}
