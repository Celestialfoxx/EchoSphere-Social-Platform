package handler

import (
	"around/constants"
	"around/model"
	"around/service"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"time"

	jwt "github.com/form3tech-oss/jwt-go"
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,32}$`)

func signinHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Received one signin request")

	// 1.process request
	//  Get User information from client
	decoder := json.NewDecoder(r.Body)
	var user model.User
	if err := decoder.Decode(&user); err != nil {
		writeError(w, http.StatusBadRequest, "Cannot decode user data from client")
		fmt.Printf("Cannot decode user data from client %v\n", err)
		return
	}

	//2. handle request
	// check if user existed
	success, err := service.CheckUser(user.Username, user.Password)

	//err有错误是service端的查找错误， 返回500
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to read user from Elasticsearch")
		fmt.Printf("Failed to read user from Elasticsearch %v\n", err)
		return
	}

	//success为false是用户名和密码有问题， 返回400
	if !success {
		writeError(w, http.StatusUnauthorized, "User doesn't exist or wrong password")
		fmt.Printf("User doesn't exist or wrong password\n")
		return
	}

	//3. generate token and return
	//调用jwt包生成token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": user.Username,
		//exp表示什么时候到期
		"exp": time.Now().Add(time.Hour * 24).Unix(),
	})

	// Phase 1: sign tokens with an environment-backed secret and return JSON.
	tokenString, err := token.SignedString([]byte(constants.JWTSecret()))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to generate token")
		fmt.Printf("Failed to generate token %v\n", err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"token": tokenString})
}

func signupHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Received one signup request")

	// 1. process request
	decoder := json.NewDecoder(r.Body)
	var user model.User
	if err := decoder.Decode(&user); err != nil {
		writeError(w, http.StatusBadRequest, "Cannot decode user data from client")
		fmt.Printf("Cannot decode user data from client %v\n", err)
		return
	}

	// Phase 1: validate username/password before writing anything to Elasticsearch.
	if !validUsername(user.Username) || !validPassword(user.Password) {
		writeError(w, http.StatusBadRequest, "Invalid username or password")
		fmt.Printf("Invalid username or password\n")
		return
	}

	// 2. handle request
	success, err := service.AddUser(&user)

	// 后端失败，返回500
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to save user to Elasticsearch")
		fmt.Printf("Failed to save user to Elasticsearch %v\n", err)
		return
	}

	//用户名密码错误， 返回400
	if !success {
		writeError(w, http.StatusBadRequest, "User already exists")
		fmt.Println("User already exists")
		return
	}
	fmt.Printf("User added successfully: %s.\n", user.Username)
	writeJSON(w, http.StatusCreated, map[string]string{"username": user.Username})
}

func validUsername(username string) bool {
	return usernamePattern.MatchString(username)
}

func validPassword(password string) bool {
	return len(password) >= 8 && len(password) <= 72
}
