package main

import (
	"html/template"
	"log"
	"net/http"
)

var tmplt *template.Template

func main() {

	Mux := http.NewServeMux()
	tmplt = template.Must(template.ParseFiles(
		"C:/Users/Pinky/Documents/go_assets/server/templates/main_page.html",
		"C:/Users/Pinky/Documents/go_assets/server/templates/page.html",
	))

	Mux.HandleFunc("/ss", handle1)
	if err := http.ListenAndServe(":8080", Mux); err != nil {
		log.Fatal("Ошибка создания сервера", err)
	}
	log.Println("Sever is load")
}

func handle1(w http.ResponseWriter, req *http.Request) {
	err := tmplt.ExecuteTemplate(w, "page.html", nil)
	if err != nil {
		http.Error(w, err.Error(), 500)
	}
}
