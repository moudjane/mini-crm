package main

import (
	"github.com/moudjane/mini-crm/internal/app"
	"github.com/moudjane/mini-crm/internal/storage"
)

func main() {
	var store = storage.NewMemoryStore()
	app.Run(store)
}
