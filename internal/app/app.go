package app

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/moudjane/mini-crm/internal/storage"
)

func readLine(reader *bufio.Reader) string {
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func readUserChoice(reader *bufio.Reader) int {
	choice, err := strconv.Atoi(readLine(reader))
	if err != nil {
		return -1
	}
	return choice
}

func readInteger(reader *bufio.Reader) int {
	id, err := strconv.Atoi(readLine(reader))
	if err != nil {
		fmt.Println("Error: Invalid ID. Please enter a number.")
		return -1
	}
	return id
}

func handleAddContact(reader *bufio.Reader, storer storage.Storer) {
	fmt.Print("Enter contact name: ")
	name := readLine(reader)

	fmt.Print("Enter contact email: ")
	email := readLine(reader)

	contact := &storage.Contact{
		Name:  name,
		Email: email,
	}
	if err := storer.Add(contact); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("Contact '%s' added with ID %d.\n", contact.Name, contact.ID)
}

func handleListContacts(store storage.Storer) {
	contacts, err := store.GetAll()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	if len(contacts) == 0 {
		fmt.Println(" No contacts to display.")
		return
	}
	fmt.Println("\n--- Contact List ---")
	for _, c := range contacts {
		fmt.Printf("ID: %d, Name: %s, Email: %s\n", c.ID, c.Name, c.Email)
	}
}

func handleUpdateContact(reader *bufio.Reader, store storage.Storer) {
	fmt.Print("Enter the ID of the contact to update: ")
	id := readInteger(reader)
	if id == -1 {
		return
	}

	existing, err := store.GetByID(id)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Updating '%s'. Leave blank to keep current value.\n", existing.Name)

	fmt.Printf("New name (%s): ", existing.Name)
	newName := readLine(reader)

	fmt.Printf("New email (%s): ", existing.Email)
	newEmail := readLine(reader)

	if err := store.Update(id, newName, newEmail); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Println("Contact updated successfully.")
}

func handleDeleteContact(reader *bufio.Reader, store storage.Storer) {
	fmt.Print("Enter the ID of the contact to delete: ")
	id := readInteger(reader)
	if id == -1 {
		return
	}

	if err := store.Delete(id); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Contact with ID %d has been deleted.\n", id)
}

func Run(store storage.Storer) {
	flagName := flag.String("add-name", "", "Name of the contact to add")
	flagEmail := flag.String("add-email", "", "Email of the contact to add")
	flag.Parse()

	if *flagName != "" && *flagEmail != "" {
		_ = store.Add(&storage.Contact{Name: *flagName, Email: *flagEmail})
		fmt.Println("Contact added via flags.")
		return
	}

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Welcome to the Mini CRM v3!")

	for {
		fmt.Println("\n--- Main Menu ---")
		fmt.Println("1. Add a contact")
		fmt.Println("2. List contacts")
		fmt.Println("3. Update a contact")
		fmt.Println("4. Delete a contact")
		fmt.Println("5. Exit")
		fmt.Print("Your choice: ")

		switch readUserChoice(reader) {
		case 1:
			handleAddContact(reader, store)
		case 2:
			handleListContacts(store)
		case 3:
			handleUpdateContact(reader, store)
		case 4:
			handleDeleteContact(reader, store)
		case 5:
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid option, please try again")
		}
	}
}
