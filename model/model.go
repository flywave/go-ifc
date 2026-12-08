// Package model organizes IFC entities into a document and writes it as an
// ISO 10303-21 STEP file.
package model

import (
	"bytes"
	"io"
	"os"

	"github.com/flywave/go-ifc/step"
)

// Model is one IFC document: a schema, a header, and an ordered entity table
// with STEP instance ids.
type Model struct {
	Schema   string
	Header   step.Header
	entities []step.Entity
	byID     map[uint32]step.Entity
	nextID   uint32
}

// New returns an empty model for the given schema ("IFC4").
func New(schema string) *Model {
	h := step.DefaultHeader()
	if schema != "" {
		h.Schema = []string{schema}
	}
	return &Model{
		Schema: schema,
		Header: h,
		byID:   map[uint32]step.Entity{},
		nextID: 1,
	}
}

// Add assigns the next STEP id to e and adds it to the model. It returns the
// id.
func (m *Model) Add(e step.Entity) uint32 {
	if e == nil {
		return 0
	}
	id := m.nextID
	m.nextID++
	e.SetEntityID(id)
	m.entities = append(m.entities, e)
	m.byID[id] = e
	return id
}

// AddWithID adds e under an explicit id, for importing an existing document.
func (m *Model) AddWithID(id uint32, e step.Entity) {
	if e == nil || id == 0 {
		return
	}
	e.SetEntityID(id)
	m.entities = append(m.entities, e)
	m.byID[id] = e
	if id >= m.nextID {
		m.nextID = id + 1
	}
}

// ByID returns the entity with the given STEP id.
func (m *Model) ByID(id uint32) step.Entity { return m.byID[id] }

// Entities returns the entity table in insertion order.
func (m *Model) Entities() []step.Entity { return m.entities }

// Len returns the number of entities.
func (m *Model) Len() int { return len(m.entities) }

// SetHeader replaces the header.
func (m *Model) SetHeader(h step.Header) {
	if h.Schema == nil && m.Schema != "" {
		h.Schema = []string{m.Schema}
	}
	m.Header = h
}

// Write writes the STEP document to w.
func (m *Model) Write(w io.Writer) error {
	sw := step.NewWriter(w)
	sw.WriteModel(m.Header, m.entities)
	return sw.Err()
}

// Bytes returns the STEP document as a byte slice.
func (m *Model) Bytes() ([]byte, error) {
	var buf bytes.Buffer
	if err := m.Write(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// WriteFile writes the STEP document to path.
func (m *Model) WriteFile(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := m.Write(f); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
