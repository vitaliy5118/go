package main

import (
	"fmt"
	"lesson_4/collection"
	"lesson_4/document"
	"lesson_4/store"
)

func main() {
	store := documentstore.NewStore()

	_, users := store.CreateCollection("users", &collection.CollectionConfig{
		PrimaryKey: "id",
	})

	doc := document.Document{Fields: map[string]document.DocumentField{
		"id": {
			Type:  document.DocumentFieldTypeString,
			Value: "u1",
		},
		"name": {
			Type:  document.DocumentFieldTypeString,
			Value: "John",
		},
	}}

	users.Put(doc)

	u, ok := users.Get("u1")
	if !ok {
		fmt.Println("user not found")
		return
	}
	fmt.Println(ok, u.Fields["name"].Value)
}
