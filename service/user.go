package service

import (
	"fmt"
	"reflect"

	"around/backend"
	"around/constants"
	"around/model"

	"github.com/olivere/elastic/v7"
	"golang.org/x/crypto/bcrypt"
)

func CheckUser(username, password string) (bool, error) {
	//boolean query可以设置必须满足
	query := elastic.NewBoolQuery()
	// Phase 1: query by username only; password verification is done with bcrypt locally.
	query.Must(elastic.NewTermQuery("username", username))
	searchResult, err := backend.ESBackend.ReadFromES(query, constants.USER_INDEX)
	if err != nil {
		return false, err
	}

	var utype model.User
	for _, item := range searchResult.Each(reflect.TypeOf(utype)) {
		u := item.(model.User)
		if bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)) == nil {
			fmt.Printf("Login as %s\n", username)
			return true, nil
		}
	}
	return false, nil
}

func AddUser(user *model.User) (bool, error) {
	//1. check is username existed
	query := elastic.NewTermQuery("username", user.Username)
	searchResult, err := backend.ESBackend.ReadFromES(query, constants.USER_INDEX)
	if err != nil {
		return false, err
	}

	//if existed, return false
	if searchResult.TotalHits() > 0 {
		return false, nil
	}

	// Phase 1: store a bcrypt hash instead of the raw password.
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return false, err
	}
	userToSave := *user
	userToSave.Password = string(hashedPassword)

	//if not, save to ES
	err = backend.ESBackend.SaveToES(&userToSave, constants.USER_INDEX, user.Username)
	if err != nil {
		return false, err
	}
	fmt.Printf("User is added: %s\n", user.Username)
	return true, nil
}
