package main

import (

	"gorm.io/gorm"
)

type Users struct {
	gorm.Model
	FullName string `valid:"required~Your full name is required"`
	Email string `valid:"email~Your email is invalid,required~Your email is required"`
	Age uint `valid:"range(18|100)~Your age must be between 18 and 100"`
	GPA float32 `valid:"range(1|4)~Your GPA must be between 1 and 4"`
}