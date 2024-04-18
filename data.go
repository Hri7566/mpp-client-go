package main

import (
	"log"
	"strconv"

	"github.com/syndtr/goleveldb/leveldb"
)

var db leveldb.DB

func SetupDb() {
	db, err := leveldb.OpenFile("./bot2024.db", nil)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()
}

func GetBalance(uid string) (float64, error) {
	s, err := db.Get([]byte("userbal~" + uid), nil)
	log.Println("here")
	bal, _ := strconv.ParseFloat(string(s), 64)
	return bal, err
}

func SetBalance(uid string, bal float64) (error) {
	s := strconv.FormatFloat(bal, 'f', -1, 64)
	err := db.Put([]byte("userbal~" + uid), []byte(s), nil)
	return err
}
