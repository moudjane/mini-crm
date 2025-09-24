package storage

import "errors"

type MemoryStore struct {
	contacts map[int]*Contact
	nextID   int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		contacts: make(map[int]*Contact),
		nextID:   1,
	}
}

func (ms *MemoryStore) Add(contact *Contact) error {
	contact.ID = ms.nextID
	ms.contacts[contact.ID] = contact
	ms.nextID++
	return nil
}

func (ms *MemoryStore) GetAll() ([]*Contact, error) {
	all := make([]*Contact, 0, len(ms.contacts))
	for _, c := range ms.contacts {
		all = append(all, c)
	}
	return all, nil
}

func (ms *MemoryStore) GetByID(id int) (*Contact, error) {
	c, ok := ms.contacts[id]
	if !ok {
		return nil, errors.New("Contact not found")
	}
	return c, nil
}

func (ms *MemoryStore) Update(id int, newName, newEmail string) error {
	c, err := ms.GetByID(id)
	if err != nil {
		return err
	}
	if newName != "" {
		c.Name = newName
	}
	if newEmail != "" {
		c.Email = newEmail
	}
	return nil
}

func (ms *MemoryStore) Delete(id int) error {
	if _, ok := ms.contacts[id]; !ok {
		return errors.New("Contact not found")
	}
	delete(ms.contacts, id)
	return nil
}
