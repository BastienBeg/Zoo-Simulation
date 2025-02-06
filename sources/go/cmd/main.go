package main

import (
	"fmt"
	"time"
	"zoo-panic/server"
	"zoo-panic/simulation"
)

func main() {
	// Possibilité d'ajouter des agents de manière déterministe en ajoutant directement les objets à la liste
	var listAgent []simulation.Agent
	s := simulation.NewSimulation(listAgent,
		1000,
		600*time.Second,
		simulation.NumberOfCage,
		simulation.MapWidth,
		simulation.MapHeight,
		simulation.ExitWidth,
		simulation.CageOfWidth,
		simulation.CageHeigth,
		50,
		3)

	wsServer := server.NewWebSocketServer(s)
	fmt.Println("Starting WebSocket server at :8080")
	go wsServer.Start(":8080")
	select {}
}
