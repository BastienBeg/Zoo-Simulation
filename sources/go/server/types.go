package server

import (
	"sync"

	"github.com/gorilla/websocket"
)

type SimulationInterface interface {
	GetSimulationMap() map[string]interface{}
	GetSimulationState() map[string]interface{}
	ProcessAction(action map[string]interface{}) bool
	GetEventStream() chan map[string]interface{}

	Run()
}

type WebSocketServer struct {
	upgrader     websocket.Upgrader
	clients      map[*websocket.Conn]bool
	lock         sync.Mutex
	simInterface SimulationInterface
	actions      chan map[string]interface{} // Canal pour gérer les actions client
	vitesse      int
}

type MapJSON struct {
	MaxWidth  int     `json:"maxWidth"`
	MaxHeight int     `json:"maxHeight"`
	Grille    [][]int `json:"grille"`
}

type SimulationSettingsMessage struct {
	Type          string `json:"type"`
	NumberOfCages int    `json:"numberOfCages"`
	Width         int    `json:"width"`
	Height        int    `json:"height"`
	ExitWidth     int    `json:"exitWidth"`
	CageHeight    int    `json:"cageHeight"`
	CageWidth     int    `json:"cageWidth"`
}
