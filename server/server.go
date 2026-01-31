package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strconv"

	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

// var Reset = "\033[0m"
// var Red = "\033[31m"
var Green = "\033[32m"
var Yellow = "\033[33m"

// var Blue = "\033[34m"
// var Purple = "\033[35m"
var Cyan = "\033[36m"

//var Gray = "\033[37m"
//var White = "\033[97m"

func dbConnect() *sql.DB {
	db, err := sql.Open("postgres", "host=192.168.122.1 port=5432 user=postgres password=password dbname=welearn sslmode=disable")
	if err != nil {
		fmt.Println(err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(":P Successfull connected to the database!")
	return db
}

func inscription(w http.ResponseWriter, r *http.Request) {
	fmt.Println("/register Incoming request")
	if r.Method != http.MethodPost {
		http.Error(w, "<h2>Bad Methode</h2>", http.StatusMethodNotAllowed)
		w.Write([]byte(fmt.Sprintf("<h1>Methode non autoriser</h1>")))
		return
	}

	if err := r.ParseForm(); err != nil {
		fmt.Fprintf(w, "formulaire erreur %v", err, http.StatusBadRequest)
	}
	nom := r.FormValue("nom")
	prenom := r.FormValue("prenom")
	email := r.FormValue("email")
	password := r.FormValue("password")
	confirm := r.FormValue("confirm_password")
	role := "etudiant"

	HashPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Error pass Hash", http.StatusInternalServerError)
		return
	}

	if password != confirm {
		fmt.Fprintln(w, "mot de passe incoherant")
	}
	db := dbConnect()
	tx, err := db.Begin()
	if err != nil {
		http.Error(w, "Transaction break!", http.StatusInternalServerError)
	}

	var userID int64
	err = tx.QueryRow(`insert into utilisateur(nom ,prenom, email, password, role) values ($1, $2, $3, $4, $5) returning utilisateurid`, nom, prenom, email, string(HashPassword), role).Scan(&userID)
	if err != nil {
		tx.Rollback()
		http.Error(w, "Transaction break! Rollback on", http.StatusInternalServerError)
		return
	}

	//inserer un etudiant
	_, err = tx.Exec(`insert into etudiant(nom, prenom, matricule, email, utilisateurid) values($1, $2, generer_matricule(), $3, $4)`, nom, prenom, email, userID)
	if err != nil {
		tx.Rollback()
		http.Error(w, "Inscription into etudiant fail! Rollback on", http.StatusInternalServerError)
		fmt.Println(err)
		return
	}

	//faire le commit
	err = tx.Commit()
	if err != nil {
		http.Error(w, "Commit Failed!", http.StatusInternalServerError)
	}

	//coockie
	http.SetCookie(w, &http.Cookie{
		Name:     strconv.FormatInt(userID, 10),
		Value:    strconv.FormatInt(userID, 10),
		Path:     "/register",
		HttpOnly: true,
	})

	//redirection
	http.Redirect(w, r, "/login", http.StatusSeeOther)

	//recuperer le dernier etudiant
	var matricule string
	err = db.QueryRow(`select matricule from etudiant order by etudiantid desc limit 1`).Scan(&matricule)
	if err != nil {
		http.Error(w, "Erreur recuperation etudiant", http.StatusInternalServerError)
	}

	fmt.Println("/register Done!")
}

func connexion(w http.ResponseWriter, r *http.Request) {
	fmt.Println("/signin called!")
	var utilisateurID int64
	var nom string
	var prenom string
	var email string
	var password string
	var role string
	Email := r.FormValue("email")
	Password := r.FormValue("password")
	db := dbConnect()
	sql := `select * from utilisateur where email = $1`
	err := db.QueryRow(sql, Email).Scan(&utilisateurID, &nom, &prenom, &email, &password, &role)
	if err != nil {
		fmt.Println(err)
	}

	//fmt.Println(Password)
	fmt.Println(password)
	//fmt.Println(Email)
	fmt.Println(email)
	err = bcrypt.CompareHashAndPassword([]byte(password), []byte(Password))
	if err == nil {
		http.Redirect(w, r, "/acceuil", http.StatusSeeOther)
	}
	fmt.Println("/signin Done!")
}

func main() {
	//ajout des mimes

	fmt.Println(Cyan + "starting tenezus server")
	http.Handle("/", http.StripPrefix("/", http.FileServer(http.Dir("game"))))
	http.Handle("/server/", http.StripPrefix("/server/", http.FileServer(http.Dir("../static/styles/"))))
	http.HandleFunc("/inscription", inscription)
	http.HandleFunc("/connexion", connexion)

	fmt.Println(Green + "starting /, Done...")

	//lien pour s'inscrire
	http.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "../static/register.html")
		fmt.Println("incomming request /register")
	})

	//lien pour se connecter
	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "../static/login.html")
	})

	//lien pour acceuil
	http.HandleFunc("/acceuil", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cross-Origine-Embedder-Policy", "require-corp")
		w.Header().Set("Cross-Origine-Opener-Policy", "same-origin")
		http.ServeFile(w, r, "../static/acceuil.html")
	})

	//lien pour le jeu
	http.Handle("/game", http.StripPrefix("/game", http.FileServer(http.Dir("game"))))

	//pour les images
	http.Handle("/images/", http.StripPrefix("/images/", http.FileServer(http.Dir("../static/images/"))))

	fmt.Println(Green + "starting /settings, Done...")
	port := ":9000"
	fmt.Println(Yellow + "Server successfull start")
	fmt.Println(Yellow+"Listening on port", port)
	log.Fatal(http.ListenAndServe(port, nil))

}
