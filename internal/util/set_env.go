package util

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"time"
)

func MapEnv(path string) (map[string]string, error) {
	m := make(map[string]string, 5)
	file, err := os.OpenFile(path, os.O_RDONLY, os.ModePerm)
	if err != nil {
		return m, err
	}

	bufIo := bufio.NewReader(file)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
loop:
	for {
		select {
		case <-ctx.Done():
			return m, errors.New("prosessing set-env timeout")
		default:
			line, _, err := bufIo.ReadLine()
			if err != nil {
				if errors.Is(err, io.EOF) {
					break loop
				}
				return m, err
			}
			split := strings.SplitN(string(line), "=", 2)
			if len(split) == 2 {
				m[split[0]] = split[1]
			}
		}
	}
	return m, nil
}

func SetEnv(path string) error {
	file, err := os.OpenFile(path, os.O_RDONLY, os.ModePerm)
	if err != nil {
		return err
	}

	bufIo := bufio.NewReader(file)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	for {
		select {
		case <-ctx.Done():
			return errors.New("prosessing set-env timeout")
		default:
			line, _, err := bufIo.ReadLine()
			if err != nil {
				if errors.Is(err, io.EOF) {
					return nil
				}
				return err
			}
			split := strings.Split(string(line), "=")
			if len(split) == 2 {
				err = os.Setenv(split[0], split[1])
				if err != nil {
					return err
				}
			}
		}
	}

}
