// @title Toko Belanja Golang API
// @version 1.0
// @description API backend untuk Toko Belanja (Hacktiv8 Final Project 4)
// @contact.name Kelompok 3 GLNG-KS07
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
package main

import "finalProject4/handler"

func main() {
	handler.StartApp()
}
