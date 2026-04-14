package helpers

import (
	"authentication/config"
	"context"
	"errors"
	"time"

	"github.com/dgrijalva/jwt-go"
	"go.mongodb.org/mongo-driver/bson"
	"golang.org/x/crypto/bcrypt"
)

type Claims struct {
	UserId string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`

	jwt.StandardClaims
}

var jwtKey []byte

// Set key
func SetJWTKey(key string) {
	jwtKey = []byte(key)
}

// Get key
func GetJWTKey() []byte {
	// return []byte(jwtKey)
	return jwtKey
}

// Validate token
func ValidateToken(tokenString string) (*Claims, error) {
	secretKey := GetJWTKey()

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("Invalid Token")
}

func GenerateToken(email, userID, userType string) (string, string) {

	// time.Now() → current time
	// .Add(...) → adds duration
	// .Unix() → converts to timestamp (seconds)

	// Access token → expires in 24 hours
	// Refresh token → expires in 7 days
	tokenExpiry := time.Now().Add(24 * time.Hour).Unix()
	refreshTokenExpiry := time.Now().Add(7 * 24 * time.Hour).Unix()

	// This is your custom data (payload) inside the token:
	claims := &Claims{
		Email:  email,
		UserId: userID,
		Role:   userType,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: tokenExpiry, //when token becomes invalid
		},
	}

	// Refresh token:

	// Only contains expiry (no user data)
	// Used to generate new access tokens later
	refreshClaims := &Claims{
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: refreshTokenExpiry,
		},
	}

	// Generating the tokens
	// Signing algorithm → ES256 (Elliptic Curve)
	// Payload → claims
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// onverts token → string
	signedAccessToken, err := accessToken.SignedString(jwtKey)
	if err != nil {
		panic(err)
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	signedRefreshToken, err := refreshToken.SignedString(jwtKey)
	if err != nil {
		panic(err)
	}

	return signedAccessToken, signedRefreshToken
}

func UpdateAllToken(signedToken, signedRefreshToken, userID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	userCollection := config.OpenCollection("users")

	// 	MongoDB update query:

	// $set → updates fields
	// Updates:
	// token
	// refresh token
	// updated time

	updateObj := bson.D{
		{"$set", bson.D{
			{"token", signedToken},
			{"refresh_token", signedRefreshToken},
			{"updated_at", time.Now()},
		}},
	}

	filter := bson.M{"user_id": userID}
	_, err := userCollection.UpdateOne(ctx, filter, updateObj)
	return err

}

func HashPassword(password *string) *string {
	bytes, err := bcrypt.GenerateFromPassword([]byte(*password), bcrypt.DefaultCost)

	if err != nil {
		panic(err)
	}

	hashedPwd := string(bytes)
	return &hashedPwd
}

func VerifyPassword(foundPwd, pwd string) (bool, error) {
	// foundPwd → hashed password from DB
	// pwd → plain password from user
	err := bcrypt.CompareHashAndPassword([]byte(foundPwd), []byte(pwd))
	return err == nil, err
}
