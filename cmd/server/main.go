package main

import (
	"GOLANG_SERVICE/config" // const db = require('./config/db')
	"GOLANG_SERVICE/internal/routes" // const routes = require('./routes')

	"github.com/gin-gonic/gin" //importing express server  like -> const express = require('express')
)

func main() {
	config.ConnectDB() // Calls function from your config package

	// r := Short variable declaration like var r

	r := gin.Default() // like var r = gin.Default() [Creates a new HTTP server instance] [const app = express()]

	routes.SetupRoutes(r)
	// calling setupRoutes function from routes.go
	// like app.use('/api', routes)

	r.Run(":8080")
	// app.listen(8080, () => {console.log("Server running")})
	
}