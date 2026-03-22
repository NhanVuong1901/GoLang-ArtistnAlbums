package album

import (
	"fmt"
	"net/http"
	"server1/internal/auth"
	"server1/internal/user"

	"github.com/gin-gonic/gin"
)

var lastID = 3

func GenerateAlbumID() string {
	lastID++
	return fmt.Sprintf("%d", lastID)
}

func EnSureArtistOwnerID(ctx *gin.Context, a *album) bool {
	role := auth.GetRole(ctx)
	userID := auth.GetUserID(ctx)

	if role != string(user.RoleArtist) {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "Only Artists could access"})
		return false
	}

	if a.OwnerID != userID {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "It is not belong to you"})
		return false
	}

	return true
}

func DeleteAlbumHandler(ctx *gin.Context) {
	id := ctx.Param("id")

	existing := GetOne(id)

	if existing == nil {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "not found"})
		return
	}

	if !EnSureArtistOwnerID(ctx, existing) {
		return
	}

	if !DeleteOne(id) {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "can not delete album"})
		return
	}
	ctx.Status(http.StatusNoContent)
}

func GetAllHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, GetAll())
}

func GetOneHandler(ctx *gin.Context) {
	id := ctx.Param("id")

	a := GetOne(id)
	if a == nil {
		ctx.JSON(http.StatusNotFound, gin.H{"msg": "album not found"})
		return
	}

	ctx.JSON(http.StatusOK, a)
}

func CreateAlbumHandler(ctx *gin.Context) {
	var newAlbum album

	if err := ctx.BindJSON(&newAlbum); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "invalid request"})
		return
	}

	newAlbum.OwnerID = auth.GetUserID(ctx)
	newAlbum.ID = GenerateAlbumID()

	created := CreateOne(newAlbum)

	ctx.JSON(http.StatusCreated, created)
}

func UpdateAlbumHandler(ctx *gin.Context) {
	id := ctx.Param("id")

	existing := GetOne(id)
	if existing == nil {
		ctx.JSON(http.StatusNotFound, gin.H{"msg": "album not found"})
		return
	}

	if !EnSureArtistOwnerID(ctx, existing) {
		return
	}

	var updated album
	if err := ctx.BindJSON(&updated); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "invalid request"})
		return
	}

	updated.ID = id
	updated.OwnerID = existing.OwnerID

	a, ok := UpdateOne(id, updated)
	if !ok {
		ctx.JSON(http.StatusInternalServerError, gin.H{"msg": "cannot update"})
		return
	}

	ctx.JSON(http.StatusOK, a)
}

func PatchAlbumHandler(ctx *gin.Context) {
	id := ctx.Param("id")

	existing := GetOne(id)
	if existing == nil {
		ctx.JSON(http.StatusNotFound, gin.H{"msg": "album not found"})
		return
	}

	if !EnSureArtistOwnerID(ctx, existing) {
		return
	}

	var updated albumForPatch
	if err := ctx.BindJSON(&updated); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "invalid request"})
		return
	}

	a, ok := UpdatePatchOne(id, updated)
	if !ok {
		ctx.JSON(http.StatusInternalServerError, gin.H{"msg": "cannot update"})
		return
	}

	ctx.JSON(http.StatusOK, a)
}
