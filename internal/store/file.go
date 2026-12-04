package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type File struct {
	mu   sync.RWMutex
	path string
	data fileData
}

type fileData struct {
	Tokens  map[string]string        `json:"tokens"`
	AWSKeys map[string]AWSCredential `json:"aws_keys"`
}

func OpenFile(path string) (*File, error) {
	f := &File{path: path}
	if err := f.load(); err != nil {
		return nil, err
	}
	return f, nil
}

func (f *File) PutToken(name, value string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ensure()
	f.data.Tokens[name] = value
	return f.saveLocked()
}

func (f *File) Token(name string) (string, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	value, ok := f.data.Tokens[name]
	if !ok {
		return "", ErrNotFound
	}
	return value, nil
}

func (f *File) PutAWS(name string, value AWSCredential) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ensure()
	f.data.AWSKeys[name] = value
	return f.saveLocked()
}

func (f *File) AWS(name string) (AWSCredential, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	value, ok := f.data.AWSKeys[name]
	if !ok {
		return AWSCredential{}, ErrNotFound
	}
	return value, nil
}

func (f *File) load() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ensure()
	body, err := os.ReadFile(f.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(body) == 0 {
		return nil
	}
	if err := json.Unmarshal(body, &f.data); err != nil {
		return err
	}
	f.ensure()
	return nil
}

func (f *File) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(f.path), 0o700); err != nil {
		return err
	}
	body, err := json.MarshalIndent(f.data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(f.path, append(body, '\n'), 0o600)
}

func (f *File) ensure() {
	if f.data.Tokens == nil {
		f.data.Tokens = map[string]string{}
	}
	if f.data.AWSKeys == nil {
		f.data.AWSKeys = map[string]AWSCredential{}
	}
}
