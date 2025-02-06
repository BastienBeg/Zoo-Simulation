package simulation

import (
	"fmt"
	"math"
)

type ConflictEatRequest struct {
	Agent      Agent  // ID de l'animal demandant l'accès
	VisiteurID string // ID du visiteur ciblé
	Action     func(string)
	Result     chan bool // Canal pour retourner le résultat (autorisé ou non)
}

type Moove int

const (
	BasicMoove Moove = iota
	KillMoove
	DestroyAgent
	OpenCage
)

type ConflictMovementRequest struct {
	Agent    Agent
	CurrentX float64 // Position actuelle X
	CurrentY float64 // Position actuelle Y
	TargetX  float64 // Position cible X
	TargetY  float64 // Position cible Y
	Option   Moove   // Position cible Y
	Result   chan bool
}

func StartConflictMooveService(buffer int, precision float64) chan ConflictMovementRequest {
	conflictChan := make(chan ConflictMovementRequest, buffer)

	go func() {
		lockedPositions := make(map[string]string) // Map des positions verrouillées (clé -> ID agent)
		//Loop:
		for req := range conflictChan {

			quantizedCurrentX := Quantize(req.CurrentX, precision)
			quantizedCurrentY := Quantize(req.CurrentY, precision)
			quantizedTargetX := Quantize(req.TargetX, precision)
			quantizedTargetY := Quantize(req.TargetY, precision)

			targetKey := fmt.Sprintf("%.1f,%.1f", quantizedTargetX, quantizedTargetY)
			currentKey := fmt.Sprintf("%.1f,%.1f", quantizedCurrentX, quantizedCurrentY)

			//fmt.Printf("Agent %s tente de se déplacer de %s vers %s\n", req.AgentID, currentKey, targetKey)
			if req.Option == DestroyAgent {
				if lockedPositions[currentKey] == req.Agent.Id() {
					delete(lockedPositions, currentKey)
				}
			} else if req.Option == KillMoove {
				lockedPositions[targetKey] = req.Agent.Id()
				req.Agent.SetPosition(PositionFloat{req.TargetX, req.TargetY})
				req.Result <- true
				//break Loop
			} else if req.Option == OpenCage {
				// Si la case est locked sur la porte on enlève le locked
				if _, alreadyLocked := lockedPositions[targetKey]; alreadyLocked {
					delete(lockedPositions, targetKey)
				}
			} else {
				if _, alreadyLocked := lockedPositions[targetKey]; alreadyLocked {
					req.Result <- false // Conflit : position déjà verrouillée
				} else {

					if lockedPositions[currentKey] == req.Agent.Id() {
						//fmt.Println("je detruit : ", currentKey)
						delete(lockedPositions, currentKey)
					}
					lockedPositions[targetKey] = req.Agent.Id()
					req.Agent.SetPosition(PositionFloat{req.TargetX, req.TargetY})
					req.Result <- true // Conflit résolu : accès autorisé

				}
			}
		}
	}()

	return conflictChan
}

// Quantifie une position en tronquant à la précision définie (par exemple 0.1)
func Quantize(pos float64, precision float64) float64 {
	return math.Floor(pos/precision) * precision
}

func StartConflictEatService(buffer int) chan ConflictEatRequest {
	conflictChan := make(chan ConflictEatRequest, buffer)

	go func() {
		lockedTargets := make(map[string]string) // VisiteurID -> AgentID (verrouillage)
		for req := range conflictChan {
			// log.Printf("Received request from AgentID: %s for VisiteurID: %s\n", req.AgentID, req.VisiteurID)
			_, alreadyLocked := lockedTargets[req.VisiteurID]
			if alreadyLocked {
				req.Result <- false // Conflit : visiteur déjà verrouillé
			} else {
				// log.Printf(" %s mange VisiteurID: %s\n", req.AgentID, req.VisiteurID)
				lockedTargets[req.VisiteurID] = req.Agent.Id()
				req.Action(req.VisiteurID)
				req.Result <- true // Conflit résolu : accès autorisé
			}
		}
	}()

	return conflictChan
}
