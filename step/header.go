package step

import "time"

// Header is the ISO-10303-21 HEADER section. Zero fields take the defaults
// the writer applies (a blank description, the current UTC time, and IFC4).
type Header struct {
	Description         []string
	Name                string
	TimeStamp           string
	Author              []string
	Organization        []string
	PreprocessorVersion string
	OriginatingSystem   string
	Authorization       string
	Schema              []string
}

// DefaultHeader returns the header a new model uses.
func DefaultHeader() Header {
	return Header{
		Description:         []string{""},
		Name:                "model.ifc",
		TimeStamp:           time.Now().UTC().Format("2006-01-02T15:04:05"),
		Author:              []string{""},
		Organization:        []string{""},
		PreprocessorVersion: "go-ifc",
		OriginatingSystem:   "go-ifc",
		Authorization:       "",
		Schema:              []string{"IFC4"},
	}
}

func (h Header) normalized() Header {
	def := DefaultHeader()
	if len(h.Description) == 0 {
		h.Description = def.Description
	}
	if h.Name == "" {
		h.Name = def.Name
	}
	if h.TimeStamp == "" {
		h.TimeStamp = def.TimeStamp
	}
	if len(h.Author) == 0 {
		h.Author = def.Author
	}
	if len(h.Organization) == 0 {
		h.Organization = def.Organization
	}
	if h.PreprocessorVersion == "" {
		h.PreprocessorVersion = def.PreprocessorVersion
	}
	if h.OriginatingSystem == "" {
		h.OriginatingSystem = def.OriginatingSystem
	}
	if len(h.Schema) == 0 {
		h.Schema = def.Schema
	}
	return h
}
