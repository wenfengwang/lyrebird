package store

import (
	"errors"
	"sync"
)

var ErrNotFound = errors.New("credential not found")

type AWSCredential struct {
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
}

type Memory struct {
	mu      sync.RWMutex
	tokens  map[string]string
	awsKeys map[string]AWSCredential
}

func NewMemory() *Memory {
	return &Memory{
		tokens:  map[string]string{},
		awsKeys: map[string]AWSCredential{},
	}
}

func (m *Memory) PutToken(name, value string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tokens[name] = value
}

func (m *Memory) Token(name string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.tokens[name]
	if !ok {
		return "", ErrNotFound
	}
	return value, nil
}

func (m *Memory) PutAWS(name string, value AWSCredential) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.awsKeys[name] = value
}

func (m *Memory) AWS(name string) (AWSCredential, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.awsKeys[name]
	if !ok {
		return AWSCredential{}, ErrNotFound
	}
	return value, nil
}
