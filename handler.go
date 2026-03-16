package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
)

type ShortenRequest struct {
	Url string `json:"url"`
}

type ShortenResponse struct {
	Url string `json:"url"`
	Key string `json:"key"`
}

func GetHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	ourKey := strings.TrimPrefix(r.URL.Path, "/go/")
	var ourUrl string

	err := db.QueryRow("SELECT url FROM mapa WHERE code =$1", ourKey).Scan(&ourUrl)
	if err == sql.ErrNoRows {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, ourUrl, http.StatusFound)
}

func PostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	defer r.Body.Close()

	res := ShortenRequest{}
	err := json.NewDecoder(r.Body).Decode(&res)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if res.Url == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	res2 := ShortenResponse{}

	for {
		key := RandomKey(10)

		var tmp string
		err = db.QueryRow("SELECT code FROM mapa WHERE code = $1", key).Scan(&tmp)
		if err == sql.ErrNoRows {
			_, err = db.Exec("INSERT INTO mapa (url, code) VALUES ($1, $2)", res.Url, key)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			res2.Url = res.Url
			res2.Key = key
			break
		}
	}
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(res2)

}
