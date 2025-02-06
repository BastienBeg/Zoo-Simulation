@echo off

:: Commande pour lancer le front-end
set FRONT_CMD=npm run dev
set FRONT_DIR=sources\front

:: Commande pour lancer la simulation
set GO_CMD=go run main.go
set GO_DIR=sources\go\cmd

:: Lancer le front-end dans un terminal distinct
start cmd /k "cd /d %FRONT_DIR% && %FRONT_CMD%"

:: Lancer la simulation dans un autre terminal distinct
start cmd /k "cd /d %GO_DIR% && %GO_CMD%"

:: Attendre quelques secondes
timeout /t 5 > nul

:: Ouvrir l'URL dans le navigateur par défaut (assumer que c'est http://localhost:5173 par défaut pour Vite.js)
start http://localhost:5173
