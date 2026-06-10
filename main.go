package main

import (
	"fmt"
	"net/http"
)

func rutaRaiz(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hola, mundo desde Go!")
}

func rutaBye(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Cierre de sesión exitoso. ¡Hasta pronto!")
}

func main() {
	http.HandleFunc("/", rutaRaiz)
	http.HandleFunc("/bye", rutaBye)

	http.ListenAndServe(":8080", nil)
}
