# Git - IA04


## Structure et workflow


### Structure
```bash
main
  └── develop
        ├── feature/ajout-connexion
        ├── feature/ajout-interface
        └── feature/correction-bug
```
### Workflow
- Étapes à suivre pour une tâche

1. Créer une branche feature :
- Depuis develop :


```bash
git checkout develop
git pull origin develop  # S'assurer d'avoir la dernière version
git checkout -b feature/nom-fonctionnalite
```

2. Développer localement :

- Effectuez vos changements dans votre branche feature/nom-fonctionnalite.
- Commitez régulièrement avec des messages clairs :

```bash
git add .
git commit -m "dev/fix/doc/setup : description"
```

3. Pousser votre branche vers le dépôt distant :
```bash
git push origin feature/nom-fonctionnalite
```

4. Créer une Pull Request : (optionnel, ça va nous ralentir quand même)

- Une fois votre fonctionnalité terminée, créez une Pull Request (PR) vers develop.
- Attendre pour une revue du code.

5. Revue de code et fusion :

- Examine le code pour détecter d'éventuelles erreurs ou améliorations.
- Une fois validée, la PR est fusionnée dans develop.


## Commandes de base Git

#### 1. `git clone`

- **Description** : Clone un dépôt Git distant sur votre machine locale.
- **Utilisation** :

  ```bash
  git clone <url-du-dépôt>
  ```

  Cela copie tout le contenu du dépôt distant (y compris son historique) dans un nouveau répertoire local.

#### 2. `git fetch`

- **Description** : Récupère les nouvelles données (commits, branches, etc.) depuis le dépôt distant, mais ne fusionne rien dans votre branche locale.
- **Utilisation** :

  ```bash
  git fetch
  ```

  Cela permet de mettre à jour les informations sur l'état du dépôt distant sans modifier la copie locale.

#### 3. `git pull`

- **Description** : Récupère les modifications depuis le dépôt distant et les fusionne avec votre **branche actuelle**
- **Utilisation** :

  ```bash
  git pull
  ```

  Il combine en une seule étape `git fetch` et `git merge` pour intégrer les changements distants dans votre branche locale.

#### 4. `git add`

- **Description** : Ajoute les modifications locales (nouvelles ou modifiées) à l'index (zone de staging) en préparation pour un commit.
- **Utilisation** :

  ```bash
  git add <nom-du-fichier>
  ```

  Pour ajouter tous les fichiers modifiés :

  ```bash
  git add .
  ```

  Cela prépare les fichiers pour le prochain commit.

#### 5. `git commit`

- **Description** : Enregistre les modifications ajoutées (staged) dans l'historique Git, avec un message de commit.
- **Utilisation** :

  ```bash
  git commit -m "Message décrivant les modifications"
  ```

  Cela crée un point dans l'historique des modifications du dépôt.

#### 6. `git push`

- **Description** : Envoie les commits locaux vers le dépôt distant.
- **Utilisation** :

  ```bash
  git push
  ```

  Cela met à jour le dépôt distant avec les commits locaux, généralement sur la même branche.

#### 7. `git status`

- **Description** : Affiche l'état actuel du dépôt, notamment les fichiers modifiés, ceux en attente d'ajout, et les fichiers prêts pour un commit.
- **Utilisation** :

  ```bash
  git status
  ```

#### 8. `git branch`

- **Description** : Liste toutes les branches disponibles. Peut aussi être utilisé pour créer ou supprimer des branches.
- **Utilisation** :
    - Pour lister les branches :

      ```bash
      git branch
      ```

    - Pour créer une nouvelle branche :

      ```bash
      git branch <nom-de-la-branche>
      ```

#### 9. `git checkout`

- **Description** : Permet de basculer entre les branches ou de récupérer une ancienne version d'un fichier.
- **Utilisation** :
    - Pour changer de branche :

      ```bash
      git checkout <nom-de-la-branche>
      ```

    - Pour récupérer un fichier spécifique d'un commit précédent :

      ```bash
      git checkout <commit-id> <nom-du-fichier>
      ```

#### 10. `git merge`

- **Description** : Fusionne une branche dans votre branche actuelle.
- **Utilisation** :

  ```bash
  git merge <nom-de-la-branche>
  ```

  Cela permet d'intégrer les modifications d'une autre branche dans la vôtre.

Des fois on fera ce qu'on appelle des Merge Request pour merge sur une branche protégée

#### 13. `git reset`

- **Description** : Réinitialise l'état du dépôt à un commit précédent, en retirant les modifications.
- **Utilisation** :

  ```bash
  git reset <commit-id>
  ```

  Cela permet de revenir à un état précédent du dépôt.

#### 14. `git rebase`

- **Description** : Rejoue les commits d'une branche sur une autre base.
- **Utilisation** :

  ```bash
  git rebase <nom-de-la-branche>
  ```

  Cela permet de repositionner une branche sur une autre.

#### 15. `git remote`

- **Description** : Permet de gérer les dépôts distants (ajout, suppression, etc.).
- **Utilisation** :
    - Pour lister les dépôts distants :

      ```bash
      git remote -v
      ```

    - Pour ajouter un dépôt distant :

      ```bash
      git remote add <nom-du-dépôt> <url-du-dépôt>
      ```

#### 16. `git stash`

- **Description** : Met de côté temporairement les modifications locales pour revenir à un état propre.
- **Utilisation** :

  ```bash
  git stash
  ```

  Cela sauvegarde les modifications sans les committer et vous permet de revenir à un état propre.

#### 17. `git tag`

- **Description** : Crée des tags pour marquer des versions spécifiques dans l'historique.
- **Utilisation** :

  ```bash
  git tag <nom-du-tag>
  ```

#### 18. `git rm`

- **Description** : Supprime des fichiers du suivi Git.
- **Utilisation** :

  ```bash
  git rm <nom-du-fichier>
  ```