package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
	"zoo-panic/simulation"

	"github.com/gorilla/websocket"
)

func NewWebSocketServer(simulationInterface SimulationInterface) *WebSocketServer {
	return &WebSocketServer{
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
		clients:      make(map[*websocket.Conn]bool),
		simInterface: simulationInterface,
		actions:      make(chan map[string]interface{}, 100), // Canal tamponné pour actions clients
		vitesse:      5,
	}
}

func (ws *WebSocketServer) Start(address string) error {
	http.HandleFunc("/ws", ws.handleWebSocket)
	go ws.broadcastState() // Mise à jour périodique de l'état
	go ws.processActions() // Gestion des actions client
	go ws.listenToEvents() // Écoute des événements spécifiques
	return http.ListenAndServe(address, nil)
}

func (ws *WebSocketServer) listenToEvents() {
	// fmt.Println("la")
	for event := range ws.simInterface.GetEventStream() { // Accès au canal
		// fmt.Println("ici le s", event)
		ws.notifyClients(event) // Diffuser l'événement aux clients
	}
}

// handleWebSocket gère les connexions WebSocket entrantes
func (ws *WebSocketServer) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := ws.upgrader.Upgrade(w, r, nil)
	if err != nil {
		http.Error(w, "Could not open websocket connection", http.StatusBadRequest)
		return
	}

	ws.lock.Lock()
	ws.clients[conn] = true
	ws.lock.Unlock()
	ws.sendInitialMap(conn)
	defer func() {
		ws.lock.Lock()
		delete(ws.clients, conn)
		ws.lock.Unlock()
		conn.Close()
	}()

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			break
		}
		ws.handleClientMessage(msg)
	}
}

func (ws *WebSocketServer) notifyClients(message map[string]interface{}) {
	ws.lock.Lock()
	defer ws.lock.Unlock()

	for conn := range ws.clients {
		if err := conn.WriteJSON(message); err != nil {
			fmt.Printf("Erreur d'envoi à un client : %v\n", err)
			conn.Close()
			delete(ws.clients, conn)
		}
	}
}

// handleClientMessage traite les messages envoyés par les clients
func (ws *WebSocketServer) handleClientMessage(msg []byte) {
	var action map[string]interface{}
	if err := json.Unmarshal(msg, &action); err != nil {
		println("Invalid message format:", string(msg))
		return
	}
	ws.actions <- action // Envoie l'action au canal pour traitement
}

// processActions traite les actions envoyées par les clients
func (ws *WebSocketServer) processActions() {
	for action := range ws.actions {
		success := false

		if action["type"] == "start_simulation" {
			fmt.Println("Received start_simulation command") // Reçoit le start de la simulation

			go ws.listenToEvents() // Écoute des événements spécifiques

			go ws.simInterface.Run()
		} else if action["type"] == "change_map" {

			fmt.Println("Received change_map command") // Reçoit le start de la simulation

			settings, ok := action["settings"].(map[string]interface{})
			if !ok {
				log.Fatalf("invalid type for settings: expected map[string]interface{}, got %T", action["settings"])
			}

			duration := time.Duration(int(settings["timeSimu"].(float64))) * time.Second
			fmt.Println("Durée", duration)
			ws.simInterface = simulation.NewSimulation(
				[]simulation.Agent{},
				1000,
				duration,
				int(settings["numberOfCages"].(float64)), // Typecast selon le type des valeurs
				int(settings["width"].(float64)),
				int(settings["height"].(float64)),
				int(settings["exitWidth"].(float64)),
				int(settings["cageWidth"].(float64)),
				int(settings["cageHeight"].(float64)),
				int(settings["maxVisitor"].(float64)),
				int(settings["numberOfGarde"].(float64)),
			)

			// Mise à jour de l'affichage
			// Envoyer l'état initial à tous les clients
			ws.notifyClients(map[string]interface{}{
				"type": "map_update",
				"map":  ws.simInterface.GetSimulationMap(),
			})

		} else if action["type"] == "vitesse_change" {
			ws.vitesse = int(action["vitesse"].(float64))
			fmt.Println(action["vitesse"], ws.vitesse)
		} else {
			success = ws.simInterface.ProcessAction(action)
			fmt.Println(action, success)
		}
	}
}

// broadcastState envoie périodiquement l'état de la simulation à tous les clients connectés
func (ws *WebSocketServer) broadcastState() {
	for {
		time.Sleep(time.Second / time.Duration(ws.vitesse)) // Intervalle de mise à jour
		state := ws.simInterface.GetSimulationState()

		ws.lock.Lock()
		for conn := range ws.clients {
			err := conn.WriteJSON(state)
			if err != nil {
				conn.Close()
				delete(ws.clients, conn)
			}
		}
		ws.lock.Unlock()
	}
}

func (ws *WebSocketServer) sendInitialMap(conn *websocket.Conn) {
	// Appelle la fonction `mapInitial` pour récupérer l'état initial
	initialState := ws.simInterface.GetSimulationMap()
	stateJSON, err := json.Marshal(initialState)
	if err != nil {
		println("Error serializing initial state:", err.Error())
		return
	}

	// Envoi de l'état initial au client
	if err := conn.WriteMessage(websocket.TextMessage, stateJSON); err != nil {
		println("Error sending initial state:", err.Error())
	}
}
