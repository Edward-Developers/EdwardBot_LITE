package database

import (
	"EdwardBot_LITE/structs"
	"fmt"

	r "gopkg.in/rethinkdb/rethinkdb-go.v6"
)

func CreateTables(session *r.Session) {
	var tableNames = []structs.Table{
		{NAME: "Settings", MULTI: true, INDEXES: []structs.Indexes{
			{NAME: "ID"},
		}},
		{NAME: "Economies", MULTI: false},
	}
	for _, table := range tableNames {
		if _, err := r.TableCreate(table.NAME).Run(session); err != nil {
			// Tabela najpewniej już istnieje — nie przerywamy tworzenia pozostałych.
			fmt.Println("Tabela " + table.NAME + " już istnieje albo błąd tworzenia:", err)
		} else {
			fmt.Println("Create the table: " + table.NAME)
		}
		if table.MULTI {
			for _, index := range table.INDEXES {
				if _, err := r.Table(table.NAME).IndexCreate(index.NAME).Run(session); err != nil {
					fmt.Println("Indeks " + index.NAME + " już istnieje albo błąd tworzenia:", err)
				}
				if _, err := r.Table(table.NAME).IndexWait().Run(session); err != nil {
					fmt.Println("błąd oczekiwania na indeks " + index.NAME + ":", err)
				}
			}
		}
	}
}
