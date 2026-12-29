package seed

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

const seedFormatVersion = 1

type namedData struct {
	name string
	data []byte
}

// LoadFS parses and validates a seed set from fsys, whose root must contain
// curriculum/*.yaml (or *.yml) and quotes.yaml.
func LoadFS(fsys fs.FS) (*Bundle, error) {
	var problems []string
	bundle := &Bundle{}

	names, err := curriculumFileNames(fsys)
	if err != nil {
		problems = append(problems, fmt.Sprintf("curriculum/: %v", err))
	}
	if len(names) == 0 && err == nil {
		problems = append(problems, "curriculum/: no .yaml files found")
	}

	var curriculumFiles []namedData
	for _, name := range names {
		data, readErr := fs.ReadFile(fsys, name)
		if readErr != nil {
			problems = append(problems, fmt.Sprintf("%s: read: %v", name, readErr))
			continue
		}
		var file CurriculumFile
		if decodeErr := decodeStrictYAML(data, &file); decodeErr != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", name, decodeErr))
			continue
		}
		bundle.Curriculum = append(bundle.Curriculum, file)
		curriculumFiles = append(curriculumFiles, namedData{name: name, data: data})
	}

	quotesData, readErr := fs.ReadFile(fsys, "quotes.yaml")
	if readErr != nil {
		problems = append(problems, fmt.Sprintf("quotes.yaml: read: %v", readErr))
	} else {
		var quotes QuotesFile
		if decodeErr := decodeStrictYAML(quotesData, &quotes); decodeErr != nil {
			problems = append(problems, fmt.Sprintf("quotes.yaml: %v", decodeErr))
		} else {
			bundle.Quotes = quotes
		}
	}

	problems = append(problems, validateBundle(bundle)...)
	if len(problems) > 0 {
		return nil, &ValidationError{Problems: problems}
	}

	bundle.CurriculumDigest = digestNamedData("csgrind-curriculum-v1", curriculumFiles)
	bundle.QuotesDigest = digestNamedData("csgrind-quotes-v1", []namedData{{name: "quotes.yaml", data: quotesData}})
	return bundle, nil
}

func curriculumFileNames(fsys fs.FS) ([]string, error) {
	entries, err := fs.ReadDir(fsys, "curriculum")
	if err != nil {
		return nil, fmt.Errorf("read directory: %w", err)
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(path.Ext(entry.Name()))
		if ext == ".yaml" || ext == ".yml" {
			names = append(names, path.Join("curriculum", entry.Name()))
		}
	}
	sort.Strings(names)
	return names, nil
}

func decodeStrictYAML(data []byte, dst any) error {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)

	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return errors.New("file is empty")
		}
		return fmt.Errorf("parse YAML: %w", err)
	}

	var extra any
	if err := dec.Decode(&extra); err == nil {
		return errors.New("multiple YAML documents are not supported")
	} else if !errors.Is(err, io.EOF) {
		return fmt.Errorf("parse trailing YAML: %w", err)
	}
	return nil
}

func digestNamedData(domain string, files []namedData) string {
	h := sha256.New()
	_, _ = io.WriteString(h, domain)
	_, _ = h.Write([]byte{0})
	for _, f := range files {
		_, _ = io.WriteString(h, f.name)
		_, _ = h.Write([]byte{0})
		_, _ = h.Write(f.data)
		_, _ = h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// LoadQuotesFS parses and validates only quotes.yaml. It exists so the landing
// page and reminders can be seeded without the Phase 5 curriculum files.
func LoadQuotesFS(fsys fs.FS) (QuotesFile, string, error) {
	data, err := fs.ReadFile(fsys, "quotes.yaml")
	if err != nil {
		return QuotesFile{}, "", &ValidationError{Problems: []string{fmt.Sprintf("quotes.yaml: read: %v", err)}}
	}
	var file QuotesFile
	if err := decodeStrictYAML(data, &file); err != nil {
		return QuotesFile{}, "", &ValidationError{Problems: []string{fmt.Sprintf("quotes.yaml: %v", err)}}
	}
	problems := &problemList{}
	validateQuotes(file, problems)
	if len(problems.items) > 0 {
		return QuotesFile{}, "", &ValidationError{Problems: problems.items}
	}
	digest := digestNamedData("csgrind-quotes-v1", []namedData{{name: "quotes.yaml", data: data}})
	return file, digest, nil
}
