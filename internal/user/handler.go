package user

import (
	"errors"
	"net/http"
	"server1/internal/auth"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type loginRequest struct {
	UserName string `json:"username"`
	Password string `json:"password"`
}

var (
	users = []User{
		{ID: "u1", UserName: "admin", PasswordHash: hashPlain("abcd1234"), Role: RoleAdmin},
		{ID: "u2", UserName: "artist1", PasswordHash: hashPlain("abcd1234"), Role: RoleArtist},
		{ID: "u3", UserName: "artist2", PasswordHash: hashPlain("abcd1234"), Role: RoleArtist},
	}
	err = errors.New("Invalid User")
)

func hashPlain(plain string) string {
	hashed, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	return string(hashed)
}
func Authenticate(username, password string) (*User, error) {
	for _, u := range users {
		if u.UserName == username {
			if e := bcrypt.CompareHashAndPassword(
				[]byte(u.PasswordHash), []byte(password),
			); e != nil {
				return nil, err
			}
			return &u, nil
		}
	}
	return nil, err
}
func LoginHandler(ctx *gin.Context) {
	var req loginRequest

	if err := ctx.BindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "invalid request"})
		return
	}

	u, err := Authenticate(req.UserName, req.Password)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"msg": "Invalid username or password"})
		return
	}

	token, err := auth.GenerateToken(u.ID, u.UserName, string(u.Role))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"msg": "Cannot generate token"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"access_token": token,
	})
}
