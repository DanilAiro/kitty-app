package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.Static("/static", "./static")
	router.LoadHTMLGlob("templates/*.html")
	router.GET("/", mainPage)

	rAuth := router.Group("/auth/")
	rAuth.GET("/register", signUpPage)

	router.Run()
}

func mainPage(c *gin.Context) {
	c.HTML(http.StatusOK, "main_page.html", gin.H{
		"Title": "kitty_app",
		"CSS": []string{
			"/static/css/general.css",
			"/static/css/header.css",
			"/static/css/main_page.css",
			"/static/css/auth_component.css",
			"/static/css/footer.css",
		},
	})
}

func signUpPage(c *gin.Context) {
	c.HTML(http.StatusOK, "register_page.html", gin.H{
		"Title": "Sign up",
		"CSS": []string{
			"/static/css/general.css",
			"/static/css/header.css",
			"/static/css/register_page.css",
			// "/static/css/form_component.css",
			"/static/css/footer.css",
		},
	})
}
