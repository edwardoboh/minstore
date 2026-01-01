package store

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	u "github.com/edwardoboh/minstore/internal/utils"
)

type Store struct {
	file *os.File
}

func NewStore(file *os.File) *Store {
	return &Store{file}
}

func (s *Store) Set(key, value string) error {
	if err := u.CheckInput(key); err != nil {
		return err
	}

	if err := u.CheckInput(value); err != nil {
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
