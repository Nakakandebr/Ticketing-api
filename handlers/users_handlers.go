package handlers

import (
	"net/http"

	"ticketing-api/config"
	"ticketing-api/models"

	"github.com/gin-gonic/gin"
)

// Create User
func CreateUser(c *gin.Context) {
	var user models.User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	query := `
		INSERT INTO users (full_name, email, phone, password)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`

	err := config.DB.QueryRow(
		query,
		user.FullName,
		user.Email,
		user.Phone,
		user.Password,
	).Scan(
		&user.ID,
		&user.CreatedAt,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create user",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "User created successfully",
		"user":    user,
	})
}


// Get All Users
func GetUsers(c *gin.Context) {

	var users []models.User

	query := `
		SELECT id, full_name, email, phone, password, created_at
		FROM users
		ORDER BY id DESC
	`

	err := config.DB.Select(&users, query)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch users",
		})
		return
	}


	c.JSON(http.StatusOK, users)
}


// Get User By ID
func GetUserByID(c *gin.Context){

	id := c.Param("id")

	var user models.User

	query := `
		SELECT id, full_name, email, phone, password, created_at
		FROM users
		WHERE id=$1
	`

	err := config.DB.Get(&user, query, id)


	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "User not found",
		})
		return
	}


	c.JSON(http.StatusOK,user)
}


// Update User
func UpdateUser(c *gin.Context){

	id := c.Param("id")

	var user models.User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":err.Error(),
		})
		return
	}


	query := `
		UPDATE users
		SET full_name=$1,
		    email=$2,
		    phone=$3,
		    password=$4
		WHERE id=$5
	`


	_,err := config.DB.Exec(
		query,
		user.FullName,
		user.Email,
		user.Phone,
		user.Password,
		id,
	)


	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{
			"error":"Failed to update user",
		})
		return
	}


	c.JSON(http.StatusOK,gin.H{
		"message":"User updated successfully",
	})
}


// Delete User
func DeleteUser(c *gin.Context){

	id := c.Param("id")


	query := `
		DELETE FROM users
		WHERE id=$1
	`


	_,err := config.DB.Exec(query,id)


	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{
			"error":"Failed to delete user",
		})
		return
	}


	c.JSON(http.StatusOK,gin.H{
		"message":"User deleted successfully",
	})
}