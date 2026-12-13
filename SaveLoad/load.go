package saveload

import (
	"encoding/json"
	"log"
	"os"

	t "github.com/MinePokemine/notetaker/Helpers/Types"
)

func Load() []*t.User {
	jsonned, err := os.ReadFile(SAVEPATH)
	if err != nil {
		log.Println("Could not find save file: " + err.Error())
		log.Println("Creating a new save file")
		return make([]*t.User, 0)
	}

	users := make([]*t.User, 0)
	err = json.Unmarshal(jsonned, &users)
	if err != nil {
		log.Println("Error reading save file json: " + err.Error())
		log.Println("Will override saved data unless closed within five seconds")
		return make([]*t.User, 0)
	}

	return users
}
