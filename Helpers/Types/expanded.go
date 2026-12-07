package t

type (
	NoteEx struct {
		UID int
		PID int
		NID int

		Data   string
		Source string
		Tags   []TagEx
	}

	TagEx struct {
		UID int
		PID int
		TID int

		Name     string
		Children []TagEx
		Parents  []TagEx
		Notes    []NoteEx
	}

	ProjectEx struct {
		User User
		PID  int

		Name  string
		Notes []NoteEx
		Tags  []TagEx
	}
)
