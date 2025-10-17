package main

import (
	"net/http"
	"strconv"

	"example.com/logistic_management/customer"
	"example.com/logistic_management/db"
	"example.com/logistic_management/middlewares"
	"example.com/logistic_management/user"
	"example.com/logistic_management/utils"
	"github.com/gin-gonic/gin"
)

// @title Logistic Management API
// @version 1.0
// @description API for a logistic management system with user authentication and post management.
// @host localhost:8080
// @BasePath /
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter your JWT token like: Bearer <token>

func CORSMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})
}

// @BasePath /

// @Summary Hello world test
// @Description Simple manage endpoint for health check
// @Tags Management
// @Produce json
// @Success 200 {object} map[string]string
// @Router /manage [get]
func manage(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "hello world"})
}

// @Summary Create a new post
// @Description Create a post (authenticated)
// @Tags Posts
// @Accept json
// @Produce json
// @Param post body customer.Customer true "Post data"
// @Security BearerAuth
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /post [post]
func post(c *gin.Context) {
	var post customer.Customer
	err := c.ShouldBindJSON(&post)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Could not create post"})
		return
	}
	username := c.GetString("username")
	post.Username = username
	err = post.Save()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not save post"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Post uploaded successfully", "post": post})
}

// @Summary Get all posts
// @Description Retrieve all posts
// @Tags Posts
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /getposts [get]
func getPosts(c *gin.Context) {
	posts := customer.GetAllPosts()
	c.JSON(http.StatusOK, gin.H{"message": "Posts found", "posts": posts})
}

// @Summary Get post by ID
// @Description Retrieve a post by its ID
// @Tags Posts
// @Produce json
// @Param id path int true "Post ID"
// @Success 200 {object} customer.Customer
// @Failure 400 {object} map[string]string
// @Router /post/{id} [get]
func getById(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not get the post related to the id"})
		return
	}
	post, err := customer.GetPostById(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "could not find"})
		return
	}
	c.JSON(http.StatusOK, post)
}

// @Summary Update post
// @Description Update a post (authenticated, owner only)
// @Tags Posts
// @Accept json
// @Produce json
// @Param id path int true "Post ID"
// @Param post body customer.Customer true "Post data"
// @Security BearerAuth
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /post/update/{id} [put]
func updatePost(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not get the post related to the id"})
		return
	}
	username := c.GetString("username")
	p, err := customer.GetPostById(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "could not find"})
		return
	}
	if p.Username != username {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authorized to update"})
		return
	}

	var post customer.Customer
	err = c.ShouldBindJSON(&post)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Could not update post"})
		return
	}

	post.ID = id
	err = post.Update()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not update post"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Post updated successfully"})
}

// @Summary Delete post
// @Description Delete a post (authenticated, owner only)
// @Tags Posts
// @Produce json
// @Param id path int true "Post ID"
// @Security BearerAuth
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /post/delete/{id} [delete]
func deletePost(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not get the post related to the id"})
		return
	}
	username := c.GetString("username")
	p, err := customer.GetPostById(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "could not find"})
		return
	}
	if p.Username != username {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authorized to delete that post"})
		return
	}

	var post customer.Customer
	post.ID = id
	err = post.Delete()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not delete post"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Post deleted successfully"})
}

// @Summary Filter posts
// @Description Filter posts by vehicle and/or location
// @Tags Posts
// @Produce json
// @Param vehicle query string false "Vehicle type"
// @Param location query string false "Location"
// @Success 200 {array} customer.Customer
// @Failure 400 {object} map[string]string
// @Router /filter [get]
func filter(c *gin.Context) {
	vehicle := c.Query("vehicle")
	location := c.Query("location")

	if vehicle == "" && location == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "At least one filter required"})
		return
	}

	posts, err := customer.GetPost(vehicle, location)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	if len(posts) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "No post found"})
		return
	}

	c.JSON(http.StatusOK, posts)
}

// @Summary Sign up
// @Description Create a new user account
// @Tags Auth
// @Accept json
// @Produce json
// @Param signup body user.Signup true "Signup data"
// @Success 201 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Router /signup [post]
func signup(c *gin.Context) {
	var s user.Signup
	err := c.ShouldBindJSON(&s)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Could not sign up"})
		return
	}
	err = s.Sign_Up()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Signed up successfully"})
}

// @Summary Login
// @Description Login with username or email and password
// @Tags Auth
// @Accept json
// @Produce json
// @Param login body user.LoginRequest true "Login credentials"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Router /login [post]
func login(c *gin.Context) {
	var r user.LoginRequest
	err := c.ShouldBindJSON(&r)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s := user.Signup{
		Username: r.Login,
		Email:    r.Login,
		Password: r.Password,
	}

	err = s.Login()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	token, err := utils.GenerateToken(s.Email, s.Username)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Could not generate token"})
	}
	c.JSON(http.StatusOK, gin.H{"message": "Logged in successfully", "token": token})
}

func main() {
	db.Initdb()
	r := gin.Default()
	r.Use(CORSMiddleware())

	authenticated := r.Group("/")
	authenticated.Use(middlewares.Authenticate)
	authenticated.POST("/post", post)
	authenticated.PUT("/post/update/:id", updatePost)
	authenticated.DELETE("/post/delete/:id", deletePost)

	r.GET("/manage", manage)
	r.GET("/getposts", getPosts)
	r.GET("/post/:id", getById)
	r.GET("/filter", filter)
	r.POST("/signup", signup)
	r.POST("/login", login)

	r.Run(":8080")
}
