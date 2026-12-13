package saveload

import (
	"time"

	t "github.com/MinePokemine/notetaker/Helpers/Types"
)

func RepeatSave(period time.Duration, data *[]*t.User) {
	for range time.Tick(period) {
		Save(*data)
	}
}
