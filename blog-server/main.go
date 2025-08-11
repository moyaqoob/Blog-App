package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type User struct {
	ID       int    `gorm:"primaryKey"`
	Name     string `gorm:"size:30;not null"`
	Email    string `gorm:"size:30;not null;uniqueIndex"`
	Password string `gorm:"not null"`
}

type App struct {
	DB *gorm.DB
}

func (a *App) signup(w http.ResponseWriter, r *http.Response) {
	if r.Request.Method != http.MethodPost {
		fmt.Print("method request failed")
		return
	}
	var req User
	data := json.NewDecoder(r.Body)
	data.DisallowUnknownFields()

	if err := data.Decode(&req); err != nil {
		fmt.Println("fill the empty field")
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err!=nil{
		return panic(err.Error())
	}
	user := User{Name: r.Name, Email: r.Email, Password: string(hashed)}
	if create, err := a.DB.Create(user);err != nil {
		fmt.Print("error creating ")
	}

	w.Write([]byte("login successful"))

}

func main() {
	router := mux.NewRouter()
	db, err := gorm.Open(postgres.Open(os.Getenv("DATABASE_URL")))
	if err != nil {
		fmt.Print("error connecting to the database")
	}

	app := &App{DB: db}

	router.HandleFunc("/signin").Methods("POST")
}
