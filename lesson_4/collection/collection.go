package collection

import documentsstore "lesson_4/document"

type Collection struct {
	cfg  *CollectionConfig
	docs map[string]documentsstore.Document
}

type CollectionConfig struct {
	PrimaryKey string
}

func NewCollection(cfg *CollectionConfig) *Collection {
	return &Collection{
		cfg:  cfg,
		docs: make(map[string]documentsstore.Document),
	}
}

func (s *Collection) Put(doc documentsstore.Document) {
	field, ok := doc.Fields[s.cfg.PrimaryKey]
	if !ok {
		return
	}
	if field.Type != documentsstore.DocumentFieldTypeString {
		return
	}

	key, ok := field.Value.(string)
	if !ok {
		return
	}

	s.docs[key] = doc
}

func (s *Collection) Get(key string) (*documentsstore.Document, bool) {
	doc, ok := s.docs[key]
	if !ok {
		return nil, false
	}
	return &doc, true
}

func (s *Collection) Delete(key string) bool {
	_, ok := s.docs[key]
	if !ok {
		return false
	}
	delete(s.docs, key)
	return true
}

func (s *Collection) List() []documentsstore.Document {
	result := make([]documentsstore.Document, 0, len(s.docs))
	for _, doc := range s.docs {
		result = append(result, doc)
	}
	return result
}
