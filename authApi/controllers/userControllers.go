package controllers

import (
	"authentication/config"
	"authentication/helpers"
	"authentication/models"
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var validate = validator.New()

var userCollection = config.OpenCollection("users")

func SignUP() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)

		defer cancel()

		var user models.User

		//Get User input
		err := c.BindJSON(&user)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		//validate user input
		validationErr := validate.Struct(user)
		if validationErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": validationErr.Error()})
			return
		}

		// Check Existing User
		// MongoDB query:

		// Checks if email OR phone already exists
		count, err := userCollection.CountDocuments(ctx, bson.M{
			"$or": []bson.M{
				{"email": user.Email},
				{"phone": user.Phone},
			},
		})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// f user exists → send error
		if count > 0 {
			c.JSON(http.StatusInternalServerError, gin.H{"error": " Email or Phone Number already exist"})
			return
		}

		// Converts plain password → hashed password
		user.Password = helpers.HashPassword(user.Password)

		//set Timestamps
		user.Created_at = time.Now()
		user.Updated_at = time.Now()

		//Generate ID
		user.ID = primitive.NewObjectID()
		user.User_id = user.ID.Hex()

		//Generate Tokens
		accessToken, refreshToken := helpers.GenerateToken(*user.Email, user.User_id, *user.Role)
		user.Token = &accessToken
		user.Refresh_token = &refreshToken

		_, insertErr := userCollection.InsertOne(ctx, user)

		if insertErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": insertErr.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "User Created Successfully"})
	}
}

func Login() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)

		defer cancel()

		var user models.User
		var foundUser models.User

		err := c.BindJSON(&user)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// MongoDB query:

		// Finds user by email
		// Stores result in foundUser
		err = userCollection.FindOne(ctx, bson.M{"email": *user.Email}).Decode(&foundUser)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Email or password"})
			return
		}

		// Compares:

		// DB password (hashed)
		// Input password (plain)
		passwordIsValid, msg := helpers.VerifyPassword(*foundUser.Password, *user.Password)

		if !passwordIsValid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": msg})
			return
		}

		token, refreshToken := helpers.GenerateToken(*foundUser.Email, foundUser.User_id, *foundUser.Role)
		helpers.UpdateAllToken(token, refreshToken, foundUser.User_id)

		c.JSON(http.StatusOK, gin.H{
			"user":          foundUser,
			"token":         token,
			"refresh_token": refreshToken,
		})
	}

}

func GetUsers() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Retrive claims form context
		claims, exists := c.Get("claims")

		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		tokenClaims, ok := claims.(*helpers.Claims)

		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid claims"})
			return

		}

		if tokenClaims.Role != "ADMIN" {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "Unauthorized"})
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		cursor, err := userCollection.Find(ctx, bson.M{})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		defer cursor.Close(ctx)

		var users []models.User
		err = cursor.All(ctx, &users)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, users)
	}

}

func GetUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestedUserID := c.Param("id")

		// Get claims from context
		claims, exists := c.Get("claims")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		tokenClaims, ok := claims.(*helpers.Claims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid claims"})
			return
		}

		userType := tokenClaims.Role
		tokenUserId := tokenClaims.UserId

		// ✅ Authorization:
		// Allow only:
		// 1. ADMIN
		// 2. Same user accessing their own data
		if userType != "ADMIN" && tokenUserId != requestedUserID {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		var user models.User

		// Fetch user from DB
		err := userCollection.FindOne(ctx, bson.M{"user_id": requestedUserID}).Decode(&user)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "User not found"})
			return
		}

		// Return user
		c.JSON(http.StatusOK, user)
	}
}
