package documentstore

import "lesson_4/collection"

type Store struct {
	collections map[string]*collection.Collection
}

func NewStore() *Store {
	return &Store{
		collections: make(map[string]*collection.Collection),
	}
}

func (s *Store) CreateCollection(name string, cfg *collection.CollectionConfig) (bool, *collection.Collection) {
	if _, ok := s.collections[name]; ok {
		return false, nil
	}

	newCollection := collection.NewCollection(cfg)
	s.collections[name] = newCollection
	return true, newCollection
}

func (s *Store) GetCollection(name string) (*collection.Collection, bool) {
	getCollection, ok := s.collections[name]
	if !ok {
		return nil, false
	}
	return getCollection, true
}

func (s *Store) DeleteCollection(name string) bool {
	_, ok := s.collections[name]
	if !ok {
		return false
	}
	delete(s.collections, name)
	return true
}
