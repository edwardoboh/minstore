package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

const DB = "store.log"

type Store struct {
	file *os.File
}

func NewStore(file *os.File) *Store {
	return &Store{file}
}

func main() {
	file, err := os.OpenFile(DB, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	s := NewStore(file)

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

func (s *Store) Set(key, value string) error {
	if err := checkInput(key); err != nil {
		return err
	}

	if err := checkInput(value); err != nil {
		return err
	}

	entry := fmt.Sprintf("%v,%v\n", key, value)
	if _, err := io.WriteString(s.file, entry); err != nil {
		return err
	}
	return nil
}

func (s *Store) Get(key string) (string, error) {
	scanner := bufio.NewScanner(s.file)
	var val string

	for scanner.Scan() {
		entry := scanner.Text()
		if strings.HasPrefix(entry, key) {
			val = strings.Split(entry, ",")[1]
		}
	}

	if err := scanner.Err(); err != nil {
		return "", err
	}

	if val == "" {
		return "", errors.New("Not found")
	}

	return val, nil
}

func checkInput(input string) error {
	if strings.Contains(input, ",") {
		return errors.New("key or value cannot contain delimiter: ,")
	}
	return nil
}
