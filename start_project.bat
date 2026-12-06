@echo off
cd /d "%~dp0"

where go >nul 2>nul || (echo Go est introuvable ^(version 1.23 ou plus^). & exit /b 1)
where npm >nul 2>nul || (echo Node.js et npm sont introuvables ^(version 22 conseillee^). & exit /b 1)

if not exist sources\front\node_modules (
  pushd sources\front
  call npm install
  popd
)

start "Back" cmd /k "cd /d sources\go && go run .\cmd"
start "Front" cmd /k "cd /d sources\front && npm run dev"

timeout /t 5 > nul
start http://localhost:5173
