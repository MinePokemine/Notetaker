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
		//panic("Error loading save file: " + err.Error())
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
