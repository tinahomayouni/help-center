package main //in barname ghabele ejras

import (
	"encoding/json" //struct to json
	"log" // log tou server
	"net/http" //lib asli go bara res va req

	"github.com/gorilla/mux" //shabie espress raftar mikone middleware dare, route param bara http req
)

/*
	Simple response struct
*/
type MessageResponse struct { // tou go baraye inke json befrestim aval struct :: soal1 :: aya struct manzour objecte?
	Message string `json:"message"` //json ke misaze esme field message yani esme key object {"message": "salam"}
}

/*
	Handler for GET /
*/
func homeHandler(w http.ResponseWriter, r *http.Request) { //shabie (req, res)=>{} :: soal2 :: jaye res va req avaz mishe inja?
	w.Header().Set("Content-Type", "application/json") //bedoune in baezi clinet ha parse nemikonan
	w.WriteHeader(http.StatusOK)// 200 ok

	response := MessageResponse{
		Message: "Hello from Gorilla Mux 🚀", //sakhte struct
	}

	json.NewEncoder(w).Encode(response) //tabdile struct be json
}

/*
	Handler for GET /users/{id}
*/
func getUserHandler(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	userID := params["id"]

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := MessageResponse{
		Message: "User ID is " + userID, //chzi k az param migire as param id
	}

	json.NewEncoder(w).Encode(response)
}

func main() {
	// create router
	router := mux.NewRouter() //tamame req az in rad mishe

	// routes
	router.HandleFunc("/", homeHandler).Methods("GET") //:: soal 3:: controller ??
	router.HandleFunc("/users/{id}", getUserHandler).Methods("GET") //tarife route

	// start server
	log.Println("Server running on http://localhost:8080") //log 
	log.Fatal(http.ListenAndServe(":8080", router)) //age server bala nayad khata chap beshe
}
