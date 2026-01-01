package main

import (
	"fmt"
	"log"
	"os"

	store "github.com/edwardoboh/minstore/internal/store"
)

const DB = "store.log"

func main() {
	if len(os.Args) < 2 {
		log.Fatalln("You have not specified a command to run. \nExample: minstore get <key>")
	}

	file, err := os.OpenFile(DB, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	s := store.NewStore(file)

	switch os.Args[1] {
	case "get":
		if len(os.Args) < 3 {
			log.Fatalln("incomplete command. \nUsage: minstore get <key>")
		}

		val, err := s.Get(os.Args[2])
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(val)
		return
	case "set":
		if len(os.Args) < 4 {
			log.Fatalln("incomplete command. \nUsage: minstore set <key> <value>")
		}

		err := s.Set(os.Args[2], os.Args[3])
		if err != nil {
			log.Fatalln(err)
		}
		fmt.Println(os.Args[3])
		return
	default:
		log.Fatalln("unknown command. valid commands are: [set, get]")
	}
}
