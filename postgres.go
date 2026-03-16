package main

func InitDB() error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS mapa (
			url TEXT NOT NULL,
			code TEXT NOT NULL UNIQUE
		)
	`)
	return err
}
