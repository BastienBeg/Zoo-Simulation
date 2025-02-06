#!/bin/bash

# Commande pour lancer le front-end
FRONT_CMD="npm run dev"
FRONT_DIR="sources/front"

# Commande pour lancer la simulation
GO_CMD="go run main.go"
GO_DIR="sources/go/cmd"

# Ouvrir le front-end dans un terminal séparé
gnome-terminal -- bash -c "cd '$FRONT_DIR' && $FRONT_CMD; exec bash"

# Ouvrir la simulation dans un autre terminal
gnome-terminal -- bash -c "cd '$GO_DIR' && $GO_CMD; exec bash"

# Attendre quelques secondes pour que le serveur démarre
sleep 5

# Récupérer l'URL générée par npm
URL=$(grep -oP 'http://\S+' <($FRONT_CMD | grep "Local:"))

# Ouvrir l'URL dans le navigateur par défaut
xdg-open "$URL"
