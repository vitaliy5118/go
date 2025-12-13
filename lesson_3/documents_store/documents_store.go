package documentsstore

type DocumentFieldType string

const (
	DocumentFieldTypeString DocumentFieldType = "string"
	DocumentFieldTypeNumber DocumentFieldType = "number"
	DocumentFieldTypeBool   DocumentFieldType = "bool"
	DocumentFieldTypeArray  DocumentFieldType = "array"
	DocumentFieldTypeObject DocumentFieldType = "object"
)

type DocumentField struct {
	Type  DocumentFieldType
	Value any
}

type Document struct {
	Fields map[string]DocumentField
}

var documents = map[string]*Document{}

func Put(doc *Document) {
	field, ok := doc.Fields["key"]
	if !ok {
		return
	}
	if field.Type != DocumentFieldTypeString {
		return
	}
	key, ok := field.Value.(string)
	if !ok {
		return
	}
	documents[key] = doc
}

func Get(key string) (*Document, bool) {
	doc, ok := documents[key]
	return doc, ok
}

func Delete(key string) bool {
	if _, ok := documents[key]; !ok {
		return false
	}

	delete(documents, key)
	return true
}

func List() []*Document {
	result := make([]*Document, 0, len(documents))

	for _, doc := range documents {
		result = append(result, doc)
	}

	return result
}
