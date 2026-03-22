package main

import (
	"net/http"
	"html/template"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.Static("/static", "./static")
	tmpl := template.New("")
	tmpl = template.Must(tmpl.ParseGlob("templates/*.html"))
	tmpl = template.Must(tmpl.ParseGlob("templates/*/*.html"))
	router.SetHTMLTemplate(tmpl)
	
	router.GET("/", mainPage)

	rAuth := router.Group("/auth/")
	rAuth.GET("/register", registerPage)
	rAuth.GET("/login", loginPage)

	router.Run()
}

func mainPage(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", gin.H{
		"Title": "kitty_app",
		"CSS": []string{
			"/static/css/general.css",
			"/static/css/header.css",
			"/static/css/footer.css",
		},
	})
}

func registerPage(c *gin.Context) {
	c.HTML(http.StatusOK, "register.html", gin.H{
		"Title": "Sign up",
		"CSS": []string{
			"/static/css/general.css",
			"/static/css/header.css",
			"/static/css/footer.css",
		},
	})
}

func loginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{
		"Title": "Sign in",
		"CSS": []string{
			"/static/css/general.css",
			"/static/css/header.css",
			"/static/css/footer.css",
		},
	})
}