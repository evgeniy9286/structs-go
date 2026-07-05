package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type User struct {
	Name        string  `json:"name"`
	Age         uint    `json:"age"`
	PhoneNumber string  `json:"phone_number"`
	IsClose     bool    `json:"is_close"`
	Rating      float64 `json:"rating"`
}

func (u *User) EnterYourDate(
	name string,
	age uint,
	phoneNumber string,
	isClose bool,
	rating float64,
) error {
	cleanPhone := strings.ReplaceAll(phoneNumber, " ", "")
	_, err := strconv.Atoi(cleanPhone)
	if err != nil {
		return errors.New("phone number must contain only digits")
	}
	switch {
	case age < 18:
		return errors.New("you are not an adult")
	case isClose:
		return errors.New("access denied because you are blocked")
	case len(cleanPhone) != 11:
		return errors.New("incorrect phone number, must be 11 digits")
	case rating > 0 && u.Rating+rating > 10:
		return errors.New("maximum rating limit is 10")
	}
	u.Name = name
	u.Age = age
	u.PhoneNumber = cleanPhone
	u.IsClose = isClose
	u.Rating += rating
	return nil
}

func (u *User) SayHello() {
	fmt.Printf(
		"Hello %s, you are %d years old, your phone number is %s, you are an adult and your rating is %.1f\n",
		u.Name,
		u.Age,
		u.PhoneNumber,
		u.Rating,
	)
}

func main() {
	t := time.Now()

	user := &User{}
	if err := user.EnterYourDate(
		"Vasia",
		19,
		"89676749784",
		false,
		10,
	); err != nil {
		fmt.Println(err)
	} else {
		user.SayHello()
	}

	fmt.Println(time.Since(t))
}
