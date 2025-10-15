package main

import (
	"fmt"
	"net/http"
)

func main(){
	http.HandleFunc("/",paginaInical)

	fmt.Println("Servidor rodando na porta 8080. Acesse http://localhost:8000")

	err := http.ListenAndServe(":8000", nil)
	if err != nil {
		fmt.Println("Erro ao iniciar o servidor", err)
	}
}

func paginaInical(w http.ResponseWriter, r*http.Request){
	fmt.Fprintf(w, "Bem-vindo ao Portal da Loja!")
}