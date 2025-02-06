package simulation

import (
	"fmt"
	"testing"
)

func TestCreateNewMap(t *testing.T) {
	m := CreateMapFromView(2, 64, 64, 5, 3, 3)
	for _, row := range m.Grille {
		fmt.Println(row)
	}

	// Exit
	fmt.Println("Exits")
	for _, exit := range m.Exits {
		fmt.Println(exit)
	}

	// Exit
	fmt.Println("Cage")
	for _, cage := range m.Cages {
		fmt.Println("Door", cage.Door)
		fmt.Println("cage", cage)
	}

}
