package api

import (
"encoding/json"
"net/http"

"linkedin-automation/internal/database"
)

type RegisterRequest struct {
Email string `json:"email"`
Password string `json:"password"`
LinkedinEmail string `json:"linkedin_email"`
LinkedinPassword string `json:"linkedin_password"`
}

func RegisterHandler(w http.ResponseWriter, r *http.Request){

var req RegisterRequest

err := json.NewDecoder(r.Body).Decode(&req)
if err != nil{
http.Error(w,"Invalid request",400)
return
}

_, err = database.DB.Exec(
"INSERT INTO users(email,password,linkedin_email,linkedin_password) VALUES(?,?,?,?)",
req.Email,
req.Password,
req.LinkedinEmail,
req.LinkedinPassword,
)

if err != nil{
http.Error(w,"User already exists",500)
return
}

w.Write([]byte("Registration successful"))

}
type LoginRequest struct{
Email string `json:"email"`
Password string `json:"password"`
}

func LoginHandler(w http.ResponseWriter, r *http.Request){

var req LoginRequest

err := json.NewDecoder(r.Body).Decode(&req)
if err != nil{
http.Error(w,"Invalid request",400)
return
}

var storedPassword string

err = database.DB.QueryRow(
"SELECT password FROM users WHERE email=?",
req.Email,
).Scan(&storedPassword)

if err != nil{
http.Error(w,"Invalid credentials",401)
return
}

if storedPassword != req.Password{
http.Error(w,"Invalid credentials",401)
return
}

w.Write([]byte("Login successful"))

}
