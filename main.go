package main

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type URL struct {
	ID           string    `json:"id"`
	OriginalURL  string    `json:"original_url"`
	ShortURL     string    `json:"short_url"`
	CreationData time.Time `json:"creationdata"`
}

var urlDB = make(map[string]URL)

func generateshortURL(OriginalURL string) string {
	hasher := md5.New()
	hasher.Write([]byte(OriginalURL))
	fmt.Println(hasher)
	data := hasher.Sum(nil)
	println("this is sum", data)
	hash := hex.EncodeToString(data)
	fmt.Println("this is hash data 8 only", hash[:8])
	return hash[:8]

}

func CreateUrl(originalURL string) string {
	short_url := generateshortURL(originalURL)
	id := short_url
	urlDB[id] = URL{
		ID:           id,
		OriginalURL:  originalURL,
		ShortURL:     short_url,
		CreationData: time.Now(),
	}
	return short_url
}

func getURL(id string) (URL, error) {
	url, ok := urlDB[id]
	if !ok {
		return URL{}, errors.New("URL not found")
	}
	return url, nil
}

func shorturlhandler(w http.ResponseWriter, r *http.Request) {
	// fmt.Fprintf(w,"hello world")
	var data struct {
		URL string `json:"url"`
	}
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, "invalid request value", http.StatusBadRequest)
		return
	}

	shortURl_ := CreateUrl(data.URL)
	// fmt.Fprint(w, shortURl)

	respo := struct {
		ShortURL string `json:"short_url"`
	}{ShortURL: shortURl_}
	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(respo)
}

func redirectend(w http.ResponseWriter, r *http.Request) {
	id  :=r.URL.Path[len("/redirect/"):]
	url,err := getURL(id)
	if err != nil{
		http.Error(w,"invalid request",http.StatusNotFound)
	}
	http.Redirect(w,r,url.OriginalURL,http.StatusFound)
}

func main() {
	// fmt.Println("hello world!")
	// OriginalURL := ""
	// generateshortURL(OriginalURL)

	http.HandleFunc("/shorten", shorturlhandler)
	http.HandleFunc("/redirect/",redirectend)

	// start server
	fmt.Println("server is running http://localhost:3000")
	err := http.ListenAndServe(":3000", nil)
	if err != nil {
		fmt.Println("error on startin server", err)
	}

}
