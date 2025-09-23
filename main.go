package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Contact struct {
	ID    int
	Name  string
	Email string
}

func (c Contact) Display() {
	fmt.Printf("ID: %d | Nom: %s | Email: %s\n", c.ID, c.Name, c.Email)
}

var contacts = map[int]Contact{}

func addContact(id int, name, email string) error {
	if _, exists := contacts[id]; exists {
		return fmt.Errorf("un contact avec l'ID %d existe déjà", id)
	}
	contacts[id] = Contact{ID: id, Name: name, Email: email}
	return nil
}

func listContacts() {
	if len(contacts) == 0 {
		fmt.Println("Aucun contact à afficher.")
		return
	}
	fmt.Println("Liste des contacts:")
	for _, c := range contacts {
		c.Display()
	}
}

func deleteContact(id int) error {
	if _, exists := contacts[id]; !exists {
		return fmt.Errorf("aucun contact trouvé avec l'ID %d", id)
	}
	delete(contacts, id)
	return nil
}

func updateContact(id int, name, email string) error {
	if _, exists := contacts[id]; !exists {
		return fmt.Errorf("aucun contact trouvé avec l'ID %d", id)
	}
	contacts[id] = Contact{ID: id, Name: name, Email: email}
	return nil
}

func readLine(reader *bufio.Reader, prompt string) (string, error) {
	fmt.Print(prompt)
	s, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(s), nil
}

func handleAdd(reader *bufio.Reader) {
	idStr, err := readLine(reader, "ID: ")
	if err != nil {
		fmt.Println("Erreur de lecture:", err)
		return
	}
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("ID invalide (doit être un entier).")
		return
	}
	name, err := readLine(reader, "Nom: ")
	if err != nil {
		fmt.Println("Erreur de lecture:", err)
		return
	}
	email, err := readLine(reader, "Email: ")
	if err != nil {
		fmt.Println("Erreur de lecture:", err)
		return
	}

	if err := addContact(id, name, email); err != nil {
		fmt.Println("Erreur:", err)
		return
	}
	fmt.Println("Contact ajouté !")
}

func handleList() { listContacts() }

func handleDelete(reader *bufio.Reader) {
	idStr, err := readLine(reader, "ID à supprimer: ")
	if err != nil {
		fmt.Println("Erreur de lecture:", err)
		return
	}
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("ID invalide (doit être un entier).")
		return
	}
	if err := deleteContact(id); err != nil {
		fmt.Println("Erreur:", err)
		return
	}
	fmt.Println("Contact supprimé.")
}

func handleUpdate(reader *bufio.Reader) {
	idStr, err := readLine(reader, "ID à mettre à jour: ")
	if err != nil {
		fmt.Println("Erreur de lecture:", err)
		return
	}
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("ID invalide (doit être un entier).")
		return
	}

	name, err := readLine(reader, "Nouveau nom: ")
	if err != nil {
		fmt.Println("Erreur de lecture:", err)
		return
	}
	email, err := readLine(reader, "Nouvel email: ")
	if err != nil {
		fmt.Println("Erreur de lecture:", err)
		return
	}

	if err := updateContact(id, name, email); err != nil {
		fmt.Println("Erreur:", err)
		return
	}
	fmt.Println("Contact mis à jour.")
}

func main() {
	flagID := flag.Int("add-id", 0, "ID du contact à ajouter")
	flagName := flag.String("add-name", "", "Nom du contact à ajouter")
	flagEmail := flag.String("add-email", "", "Email du contact à ajouter")
	flag.Parse()

	if *flagID != 0 && *flagName != "" && *flagEmail != "" {
		if err := addContact(*flagID, *flagName, *flagEmail); err != nil {
			fmt.Println("Erreur:", err)
			os.Exit(1)
		}
		fmt.Printf("Contact ajouté via flags -> ID:%d, Nom:%s, Email:%s\n", *flagID, *flagName, *flagEmail)
		return
	}

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println()
		fmt.Println("Mini-CRM (CLI) - Menu principal")
		fmt.Println("1) Ajouter un contact (ID, Nom, Email)")
		fmt.Println("2) Lister tous les contacts")
		fmt.Println("3) Supprimer un contact par ID")
		fmt.Println("4) Mettre à jour un contact")
		fmt.Println("5) Quitter l'application")
		fmt.Print("Choix: ")

		line, err := reader.ReadString('\n')
		if err != nil {
			if err.Error() == "EOF" {
				fmt.Println("\nSortie...")
				return
			}
			fmt.Println("Erreur de lecture:", err)
			continue
		}
		choice := strings.TrimSpace(line)

		switch choice {
		case "1":
			handleAdd(reader)
		case "2":
			handleList()
		case "3":
			handleDelete(reader)
		case "4":
			handleUpdate(reader)
		case "5":
			fmt.Println("Au revoir!")
			return
		default:
			fmt.Println("Choix invalide.")
		}
	}
}
