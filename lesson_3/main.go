package main

import (
	"fmt"
	"lesson_3/documents_store"
)

func main() {
	doc := &documentsstore.Document{
		Fields: map[string]documentsstore.DocumentField{
			"key": {
				Type:  documentsstore.DocumentFieldTypeString,
				Value: "DocumentKey",
			},
			"name": {
				Type:  documentsstore.DocumentFieldTypeString,
				Value: "DocumentName",
			},
		},
	}

	documentsstore.Put(doc)

	getDoc, ok := documentsstore.Get("DocumentKey")

	if ok {
		fmt.Println("Get Doc:")
		for fieldName, field := range getDoc.Fields {
			fmt.Printf("  %s (%s) = %v\n", fieldName, field.Type, field.Value)
		}
	} else {
		fmt.Println("Doc not found")
	}

	fmt.Println("Before delete:")
	for _, d := range documentsstore.List() {
		fmt.Println(d.Fields["key"].Value)
	}

	documentsstore.Delete("DocumentKey")

	fmt.Println("After delete:")
	fmt.Println(documentsstore.List())
}
