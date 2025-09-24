# Mini-CRM (CLI)

Une petite application en **Go** pour gérer des contacts depuis la ligne de commande faite par Mathis OUDJANE et Jonathan HAYOT

## Commandes possibles

### Lancer en mode interactif

```bash
go run .
```

Menu proposé :

```
1) Ajouter un contact
2) Lister tous les contacts
3) Supprimer un contact par ID
4) Mettre à jour un contact
5) Quitter
```

### Ajouter un contact directement (sans menu)

```bash
go run . -add-id <ID> -add-name "<Nom>" -add-email "<Mail>"
```

Exemple :

```bash
go run . -add-id 1 -add-name "Mathis" -add-email "mathis@example.com"
```

---

### Compilation

```bash
go build -o ./bin/crm ./cmd/crm
```

use bin :
```bash
./bin/cmd
```