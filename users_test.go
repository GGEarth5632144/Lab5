package main

import (
	"testing"
	"github.com/asaskevich/govalidator"
	. "github.com/onsi/gomega"
)

func TestFullUser(t *testing.T) {
	g := NewWithT(t)
	u := Users{
		FullName: "test",
		Email: "BOB@gmail.com",
		Age: 18,
		GPA: 4.00,
	}
	ok, err := govalidator.ValidateStruct(u)
	g.Expect(ok).To(BeTrue())
	g.Expect(err).To(BeNil())
}

func TestNoNameUser(t *testing.T) {
	g := NewWithT(t)
	u := Users{
		FullName: "",
		Email: "BOB@gmail.com",
		Age: 18,
		GPA: 4.00,
	}
	ok, err := govalidator.ValidateStruct(u)
	g.Expect(ok).NotTo(BeTrue())
	g.Expect(err).NotTo(BeNil())
	g.Expect(err.Error()).To(Equal("Your full name is required"))
}

func TestNoEmailUser(t *testing.T) {
	g := NewWithT(t)
	u := Users{
		FullName: "test",
		Email: "",
		Age: 18,
		GPA: 4.00,
	}
	ok, err := govalidator.ValidateStruct(u)
	g.Expect(ok).NotTo(BeTrue())
	g.Expect(err).NotTo(BeNil())
	g.Expect(err.Error()).To(Equal("Your email is required"))
}

func TestBadEmailUser(t *testing.T) {
	g := NewWithT(t)
	u := Users{
		FullName: "test",
		Email: "banana",
		Age: 18,
		GPA: 4.00,
	}
	ok, err := govalidator.ValidateStruct(u)
	g.Expect(ok).NotTo(BeTrue())
	g.Expect(err).NotTo(BeNil())
	g.Expect(err.Error()).To(Equal("Your email is invalid"))
}

func TestBadAgeUser(t *testing.T) {
	g := NewWithT(t)
	u := Users{
		FullName: "test",
		Email: "Nattanant@gmail.com",
		Age: 1000,
		GPA: 4.00,
	}
	ok, err := govalidator.ValidateStruct(u)
	g.Expect(ok).NotTo(BeTrue())
	g.Expect(err).NotTo(BeNil())
	g.Expect(err.Error()).To(Equal("Your age must be between 18 and 100"))
}

func TestBadGpaUser(t *testing.T) {
	g := NewWithT(t)
	u := Users{
		FullName: "test",
		Email: "Nattanant@gmail.com",
		Age: 18,
		GPA: 9.00,
	}
	ok, err := govalidator.ValidateStruct(u)
	g.Expect(ok).NotTo(BeTrue())
	g.Expect(err).NotTo(BeNil())
	g.Expect(err.Error()).To(Equal("Your GPA must be between 1 and 4"))
}