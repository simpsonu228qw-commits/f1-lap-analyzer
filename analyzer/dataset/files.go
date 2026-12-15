package dataset

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"unicode/utf8"
)

const maxBytes = 1 << 20 // 1 MiB

func ReadFile(path string) (Dataset, error) {
	file, err := os.Open(path)
	if err != nil {
		return Dataset{}, fmt.Errorf("відкриття %q: %w", path, err)
	}
	data, readErr := decode(file)
	if err := errors.Join(readErr, file.Close()); err != nil {
		return Dataset{}, fmt.Errorf("читання %q: %w", path, err)
	}
	return data, nil
}

func decode(input io.Reader) (Dataset, error) {
	// Додатковий байт дозволяє відрізнити файл на межі від завеликого.
	raw, err := io.ReadAll(io.LimitReader(input, maxBytes+1))
	if err != nil {
		return Dataset{}, err
	}
	if len(raw) > maxBytes {
		return Dataset{}, fmt.Errorf("файл перевищує 1 MiB")
	}
	if !utf8.Valid(raw) {
		return Dataset{}, fmt.Errorf("дані мають бути в UTF-8")
	}

	var data Dataset
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&data); err != nil {
		return Dataset{}, fmt.Errorf("некоректний JSON: %w", err)
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return Dataset{}, fmt.Errorf("після JSON-документа дозволено лише пробільні символи")
	}
	// Для *int64 відсутній ключ і null дають nil. У файлі дозволено лише перший випадок.
	if data.Seed == nil {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err != nil {
			return Dataset{}, err
		}
		if _, present := fields["seed"]; present {
			return Dataset{}, fmt.Errorf("seed має бути цілим числом або бути відсутнім")
		}
	}
	return data, nil
}

// WriteNew створює тільки новий файл. У разі помилки прибирає власний неповний запис.
func WriteNew(path string, content []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("створення %q: %w", path, err)
	}
	n, writeErr := file.Write(content)
	if writeErr == nil && n < len(content) {
		writeErr = io.ErrShortWrite
	}
	if err := errors.Join(writeErr, file.Close()); err != nil {
		cleanupErr := os.Remove(path)
		return fmt.Errorf("запис %q: %w", path, errors.Join(err, cleanupErr))
	}
	return nil
}
